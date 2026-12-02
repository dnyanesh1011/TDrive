package com.wails.app;

import android.app.Activity;
import android.app.Instrumentation;
import android.content.Intent;
import android.os.Bundle;
import android.os.Process;

import java.io.File;
import java.io.IOException;
import java.nio.file.Files;

public final class HeadlessProbe extends Instrumentation {
    private static native String nativeRun(String directory, String mode);
    private Bundle arguments;

    @Override
    public void onCreate(Bundle args) {
        arguments = args == null ? new Bundle() : args;
        start();
    }

    @Override
    public Activity newActivity(ClassLoader loader, String name, Intent intent) {
        throw new AssertionError("Headless probe attempted Activity creation: " + name);
    }

    @Override
    public void onStart() {
        Bundle result = new Bundle();
        result.putInt("pid", Process.myPid());
        try {
            System.loadLibrary("wails");
            File cache = getTargetContext().getCacheDir();
            String phase = arguments.getString("phase", "all");
            if ("all".equals(phase)) {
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
            Files.delete(file.toPath());
        }
        Files.delete(directory.toPath());
    }
}
