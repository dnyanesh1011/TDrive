package com.wails.app;

import android.app.Activity;
import android.app.Instrumentation;
import android.content.Intent;
import android.os.Bundle;
import android.os.Process;
import android.os.SystemClock;
import android.util.Log;
import android.webkit.WebView;

import java.io.File;
import java.io.IOException;
import java.nio.file.Files;
import java.util.concurrent.FutureTask;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.TimeUnit;

public final class HeadlessProbe extends Instrumentation {
    private static native String nativeRun(String directory, String mode);
    private Bundle arguments;
    private volatile boolean allowProbeActivity;

    @Override
    public void onCreate(Bundle args) {
        arguments = args == null ? new Bundle() : args;
        start();
    }

    @Override
    public Activity newActivity(ClassLoader loader, String name, Intent intent)
            throws InstantiationException, IllegalAccessException, ClassNotFoundException {
        if (allowProbeActivity && "com.wails.app.MainActivity".equals(name)) {
            return super.newActivity(loader, name, intent);
        }
        throw new AssertionError("Headless probe attempted Activity creation: " + name);
    }

    @Override
    public void onStart() {
        Bundle result = new Bundle();
        result.putInt("pid", Process.myPid());
        try {
            String phase = arguments.getString("phase", "all");
            boolean runtime = phase.endsWith("-first") || phase.startsWith("runtime-");
            String packageId = "com.jeetraj.tdrive." + (runtime ? "runtimeprobe" : "headlessprobe");
            if (!packageId.equals(getTargetContext().getPackageName())) throw new AssertionError("Use " + packageId);
            System.loadLibrary("wails");
            File cache = getTargetContext().getCacheDir();
            if ("foreground-first".equals(phase) || "headless-first".equals(phase)) {
                runRuntimeWithActivity("headless-first".equals(phase));
            } else if ("runtime-crash".equals(phase) || "runtime-recover".equals(phase)) {
                runRuntimeRecovery(cache, phase);
            } else if ("all".equals(phase)) {
                runTemporary(cache, "cancel", "upload", "verify", "verify");
                runTemporary(cache, "seed-interrupted", "recover");
            } else {
                String id = arguments.getString("fixture", "");
                if (!id.matches("[a-zA-Z0-9_-]{1,40}")) {
                    throw new IllegalArgumentException("Provide a unique fixture ID");
                }
                File directory = new File(cache, "headless-probe-" + id);
                if ("prepare".equals(phase)) {
                    if (!directory.mkdir()) throw new IOException("Fixture directory already exists or cannot be created");
                    try {
                        run(directory, "cancel", "upload");
                    } catch (Throwable failure) {
                        cleanup(directory);
                        throw failure;
                    }
                } else if ("reopen".equals(phase) && directory.isDirectory()) {
                    try {
                        run(directory, "verify", "verify");
                    } finally {
                        cleanup(directory);
                    }
                } else {
                    throw new IllegalArgumentException("Unknown phase or missing fixture");
                }
            }
            result.putString("stream", "\nHeadless probe passed (" + phase + ")\n");
            finish(Activity.RESULT_OK, result);
        } catch (Throwable failure) {
            result.putString("stream", "\nHeadless probe failed: " + failure + "\n");
            finish(Activity.RESULT_CANCELED, result);
        }
    }

    private void runRuntimeWithActivity(boolean headlessFirst) throws Exception {
        File files = getTargetContext().getFilesDir();
        if (headlessFirst) run(files, "runtime-prepare");
        Intent intent = new Intent(Intent.ACTION_MAIN)
                .setClassName(getTargetContext(), "com.wails.app.MainActivity")
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        allowProbeActivity = true;
        Activity activity = startActivitySync(intent);
        try {
            awaitPhase(files, "runtime-check", "waiting for probe GUI");
            awaitForeground(activity);
            Log.i("HeadlessProbe", (headlessFirst ? "headless-first" : "foreground-first")
                    + ": shared runtime and foreground onboarding ready");
            // The pinned Wails Android Quit path does not shut down services.
            // Invoke TDrive's real service hook through test-only JNI.
            run(files, "runtime-shutdown");
        } finally {
            runOnMainSync(activity::finish);
            allowProbeActivity = false;
        }
        awaitPhase(files, "runtime-reacquire", "waiting for probe shutdown");
        Log.i("HeadlessProbe", "Native runtime reacquired after MainActivity finished");
    }

    private void awaitForeground(Activity activity) throws Exception {
        long deadline = SystemClock.elapsedRealtime() + 15000;
        do {
            CompletableFuture<String> visible = new CompletableFuture<>();
            runOnMainSync(() -> {
                int id = activity.getResources().getIdentifier("webview", "id", activity.getPackageName());
                WebView view = activity.findViewById(id);
                if (view == null) {
                    visible.complete("false");
                    return;
                }
                view.evaluateJavascript(
                        "!!document.querySelector('#auth-welcome-title, #auth-setup-title')",
                        visible::complete);
            });
            if ("true".equals(visible.get(3, TimeUnit.SECONDS))) return;
            SystemClock.sleep(100);
        } while (SystemClock.elapsedRealtime() < deadline);
        throw new AssertionError("Foreground onboarding did not render");
    }

    private static void awaitPhase(File directory, String phase, String waiting) {
        long deadline = SystemClock.elapsedRealtime() + 15000;
        do {
            String error = nativeRun(directory.getAbsolutePath(), phase);
            if (error == null) return;
            if (!waiting.equals(error)) throw new AssertionError(phase + ": " + error);
            SystemClock.sleep(50);
        } while (SystemClock.elapsedRealtime() < deadline);
        throw new AssertionError(phase + ": " + waiting);
    }

    private void runRuntimeRecovery(File cache, String phase) throws Exception {
        String id = arguments.getString("fixture", "");
        if (!id.matches("[a-zA-Z0-9_-]{1,40}")) {
            throw new IllegalArgumentException("Provide a unique recovery fixture ID");
        }
        File directory = new File(cache, "headless-probe-recovery-" + id);
        if ("runtime-recover".equals(phase)) {
            if (!new File(directory, "claimed").isFile()) throw new IOException("Missing interrupted fixture");
            run(directory, phase);
            cleanup(directory);
            return;
        }
        if (!directory.mkdir()) throw new IOException("Could not reserve recovery fixture");
        FutureTask<String> claim = new FutureTask<>(() -> nativeRun(directory.getAbsolutePath(), phase));
        new Thread(claim, "synthetic-backup").start();
        File marker = new File(directory, "claimed");
        long deadline = SystemClock.elapsedRealtime() + 8000;
        while (!marker.isFile() && !claim.isDone() && SystemClock.elapsedRealtime() < deadline) {
            SystemClock.sleep(25);
        }
        if (!marker.isFile() || claim.isDone()) {
            throw new AssertionError("The synthetic job did not remain claimed: " + (claim.isDone() ? claim.get() : "timeout"));
        }
        Log.i("HeadlessProbe", "Killing isolated process with a durable uploading claim");
        Process.killProcess(Process.myPid());
    }

    private static void runTemporary(File cache, String... phases) throws IOException {
        File directory = Files.createTempDirectory(cache.toPath(), "headless-probe-").toFile();
        try {
            run(directory, phases);
        } finally {
            cleanup(directory);
        }
    }

    private static void run(File directory, String... phases) {
        for (String phase : phases) {
            String error = nativeRun(directory.getAbsolutePath(), phase);
            if (error != null) throw new AssertionError(phase + ": " + error);
        }
    }

    private static void cleanup(File directory) throws IOException {
        File[] files = directory.listFiles();
        if (files == null) throw new IOException("Could not list probe files");
        for (File file : files) {
            if (file.isDirectory()) cleanup(file);
            else Files.delete(file.toPath());
        }
        Files.delete(directory.toPath());
    }
}
