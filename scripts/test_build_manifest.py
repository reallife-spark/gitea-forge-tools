import importlib.util
import pathlib

spec = importlib.util.spec_from_file_location(
    "build_manifest", pathlib.Path(__file__).with_name("build_manifest.py")
)
build_manifest = importlib.util.module_from_spec(spec)
spec.loader.exec_module(build_manifest)


def test_canonical_repo_keeps_owner_and_local_path():
    entry = build_manifest.build_entry(
        "reallife-spark", "home", True, "/mnt/knowledge/home"
    )
    assert entry["owner"] == "reallife-spark"
    assert entry["target_owner"] == "reallife-spark"
    assert entry["canonical"] is True
    assert entry["skip"] is False
    assert entry.get("archive_only", False) is False


def test_external_public_repo_is_archive_copy():
    entry = build_manifest.build_entry("jasperan", "ckg", False, None)
    assert entry["canonical"] is False
    assert entry["target_owner"] == "jasperan"
    assert entry["skip"] is False
    assert entry["archive_only"] is True


def test_external_private_repo_is_skipped():
    entry = build_manifest.build_entry("TuringCollegeSubmissions", "secret", True, None)
    assert entry["target_owner"] == "turingcollegesubmissions"
    assert entry["skip"] is True
    assert entry["skip_reason"]
