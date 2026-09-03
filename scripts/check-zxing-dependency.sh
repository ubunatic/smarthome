#!/bin/sh
set -eu

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)

"$project_dir/gradlew" -p "$project_dir" \
    :app:dependencies --configuration debugRuntimeClasspath \
    | grep -E 'com\.journeyapps:zxing-android-embedded|com\.google\.zxing:core'
