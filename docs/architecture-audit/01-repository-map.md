# Repository map

The baseline contains 1,731 tracked paths. The [source index](22-source-code-index.md) lists each one.

| Area | Purpose |
| --- | --- |
| backend | Go domain services, storage, transport, and persistence |
| internal/app | Wails services and native integrations |
| cmd | CLI entry points |
| frontend | Svelte and TypeScript UI, generated Wails bindings, browser tests |
| build | Native projects, task definitions and packaging resources |
| scripts and .github | Build support and CI/release workflows |
| assets | Application and documentation media |
| launch-video | Separate launch-video composition |
| docs | Architecture notes |

## Recursive directory tree

```text
.github/
  release-notes/
  workflows/
assets/
backend/
  applog/
  auth/
  backfill/
  biometric/
  channelsource/
  core/
  crypto/
  daemon/
  datadir/
  galleryimage/
  livesync/
  media/
    remux/
      testdata/
  mountadapter/
  mountcache/
  mountcontent/
  mountcontroller/
  mountdav/
  mountfs/
  mountlifecycle/
  mountlocal/
  mountos/
  mountpath/
  mountpolicy/
  mountsafe/
  mountscratch/
  mountwrite/
  nativeplayer/
  photobackup/
  processlock/
  projection/
  services/
    auth/
    channel/
    encryption/
    file/
    folder/
    lifecycle/
    personaldrive/
    read/
    servicecontext/
    user/
  sync/
  tgclient/
  thumbnail/
  updater/
build/
  android/
    app/
      src/
        main/
          java/
            com/
              wails/
                app/
          res/
            layout/
            mipmap-hdpi/
            mipmap-mdpi/
            mipmap-xhdpi/
            mipmap-xxhdpi/
            mipmap-xxxhdpi/
            values/
            xml/
        test/
          java/
            com/
              wails/
                app/
    gradle/
      wrapper/
    scripts/
      deps/
  darwin/
  ios/
    scripts/
      deps/
  linux/
    appimage/
  windows/
    installer/
    store/
      Assets/
cmd/
  tdrive/
  tdrived/
docs/
  architecture/
frontend/
  bindings/
    github.com/
      wailsapp/
        wails/
          v3/
            internal/
    TDrive/
      backend/
        channelsource/
        galleryimage/
        media/
        nativeplayer/
        projection/
        services/
          file/
        updater/
      internal/
        app/
  e2e/
    fixtures/
    visual.spec.ts-snapshots/
  src/
    api/
    assets/
      fonts/
      images/
    modules/
      modals/
      photo-backup/
      renditions/
      trash/
      video/
    styles/
    types/
    ui/
      app/
      auth/
      channels/
      chrome/
      errors/
      file-list/
      gallery/
      i18n/
        catalogs/
          desktop/
          workspace/
      menus/
      mobile/
      modals/
      mount/
      notifications/
      preview/
      renditions/
      selection/
      settings/
      sidebar/
      theme/
      transfers/
      trash/
      updates/
      video/
      viewers/
internal/
  app/
launch-video/
  .hyperframes/
  assets/
  capture/
    assets/
    extracted/
  compositions/
scripts/
```

## Tracked file extensions

| Extension | Count |
| --- | --- |
| .go | 774 |
| .ts | 569 |
| .svelte | 94 |
| .png | 50 |
| .json | 37 |
| .md | 27 |
| .sh | 27 |
| .css | 26 |
| .java | 19 |
| .yml | 10 |
| .xml | 10 |
| .html | 7 |
| .ps1 | 7 |
| .svg | 7 |
| .gif | 7 |
| .mp4 | 6 |
| .plist | 5 |
| .c | 4 |
| .gradle | 3 |
| (extensionless) | 3 |
| .h | 3 |
| .txt | 3 |
| .m | 3 |
| .mjs | 2 |
| .inc | 2 |
| .woff2 | 2 |
| .mkv | 2 |
| .properties | 2 |
| .csv | 2 |
| .editorconfig | 1 |
| .zip | 1 |
| .md5 | 1 |
| .mod | 1 |
| .sum | 1 |
| .gitattributes | 1 |
| .gitignore | 1 |
| .dockerfile | 1 |
| .desktop | 1 |
| .gitkeep | 1 |
| .jar | 1 |
| .bat | 1 |
| .icns | 1 |
| .manifest | 1 |
| .pro | 1 |
| .nsh | 1 |
| .ico | 1 |
| .nsi | 1 |
