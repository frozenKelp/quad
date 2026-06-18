#!/usr/bin/env bats

setup() {
  load_lib() { . "${BATS_TEST_DIRNAME}/../lib/common.sh"; }
  load_lib
}

@test "derive_unit: .container -> .service" {
  run derive_unit web.container
  [ "$status" -eq 0 ]
  [ "$output" = "web.service" ]
}

@test "derive_unit: .kube -> .service" {
  run derive_unit pod.kube
  [ "$output" = "pod.service" ]
}

@test "derive_unit: .volume -> -volume.service" {
  run derive_unit data.volume
  [ "$output" = "data-volume.service" ]
}

@test "derive_unit: .network -> -network.service" {
  run derive_unit app.network
  [ "$output" = "app-network.service" ]
}

@test "derive_unit: .pod -> -pod.service" {
  run derive_unit web.pod
  [ "$output" = "web-pod.service" ]
}

@test "derive_unit: .image -> -image.service" {
  run derive_unit base.image
  [ "$output" = "base-image.service" ]
}

@test "derive_unit: .build -> -build.service" {
  run derive_unit ci.build
  [ "$output" = "ci-build.service" ]
}

@test "derive_unit: unknown extension fails" {
  run derive_unit notes.txt
  [ "$status" -ne 0 ]
}

@test "version_ge: greater is true" {
  run quad_version_ge 5.4.2 5.0
  [ "$status" -eq 0 ]
}

@test "version_ge: equal is true" {
  run quad_version_ge 5.0 5.0
  [ "$status" -eq 0 ]
}

@test "version_ge: lesser is false" {
  run quad_version_ge 4.9 5.0
  [ "$status" -ne 0 ]
}

@test "version_ge: 5.10 >= 5.4 (numeric, not lexical)" {
  run quad_version_ge 5.10 5.4
  [ "$status" -eq 0 ]
}

@test "detect_mode: QUAD_FORCE_ROOT=1 forces rootful" {
  QUAD_FORCE_ROOT=1 run detect_mode
  [ "$output" = "rootful" ]
}

@test "detect_mode: unset force + non-root euid is rootless" {
  # Simulate non-root by overriding id(); only meaningful when test euid != 0,
  # but the override makes it deterministic regardless of the test user.
  id() { echo 1000; }
  export -f id
  unset QUAD_FORCE_ROOT
  run detect_mode
  [ "$output" = "rootless" ]
}

@test "project_name: reads name= from .quad" {
  run project_name "${BATS_TEST_DIRNAME}/fixtures/proj-named"
  [ "$output" = "webapp" ]
}

@test "project_name: falls back to basename when no .quad" {
  tmp="$(mktemp -d)/myproj"
  mkdir -p "$tmp"
  run project_name "$tmp"
  [ "$output" = "myproj" ]
  rm -rf "$(dirname "$tmp")"
}
