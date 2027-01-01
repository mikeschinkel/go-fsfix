package test

import (
	"testing"

	"github.com/mikeschinkel/go-fsfix"
)

// TestRemoveFilesInsideTempDir shows that RemoveFiles deletes a fixture
// directory located inside the OS temp directory.
func TestRemoveFilesInsideTempDir(t *testing.T) {
	tf := fsfix.NewRootFixture("remove-inside")
	tf.AddFileFixture(t, "file.txt", &fsfix.FileFixtureArgs{Content: "x"})
	tf.Create(t)
	defer tf.Cleanup()

	if !dirExists(t, tf.Dir()) {
		t.Fatalf("fixture directory was not created: %s", tf.Dir())
	}

	tf.RemoveFiles(t)

	if dirExists(t, tf.Dir()) {
		t.Errorf("RemoveFiles left the fixture directory in place: %s", tf.Dir())
	}
}

// TestRemoveFilesOutsideTempDir shows that RemoveFiles refuses to delete a
// fixture directory located outside the OS temp directory. It moves the temp
// directory after creating the fixture, which leaves the fixture outside it.
func TestRemoveFilesOutsideTempDir(t *testing.T) {
	tf := fsfix.NewRootFixture("remove-outside")
	ff := tf.AddFileFixture(t, "file.txt", &fsfix.FileFixtureArgs{Content: "x"})
	tf.Create(t)
	defer tf.Cleanup()

	otherTempDir := t.TempDir()
	// Unix reads TMPDIR; Windows reads TMP, then TEMP.
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, otherTempDir)
	}

	tf.RemoveFiles(t)

	if !fileExists(t, ff.Filepath) {
		t.Errorf("RemoveFiles deleted a fixture outside the temp directory: %s", tf.Dir())
	}
}
