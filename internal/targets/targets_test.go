package targets_test

import (
	"os"
	"runtime"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/samlitowitz/sqlimux/internal/targets"
	"github.com/samlitowitz/sqlimux/internal/test"
	"github.com/spf13/viper"
)

func TestFromFile(t *testing.T) {
	// REFURL: https://github.com/golang/go/blob/988b718f4130ab5b3ce5a5774e1a58e83c92a163/src/path/filepath/path_test.go#L600
	// -- START -- //
	if runtime.GOOS == "ios" {
		restore := test.Chtmpdir(t)
		defer restore()
	}

	tmpDir := t.TempDir()

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal("finding working dir: ", err)
	}
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatal("entering temp dir: ", err)
	}
	defer func(dir string) {
		_ = os.Chdir(dir)
	}(origDir)
	// -- END -- //

	expectedTargets := targets.Targets{
		IncludeTargetID: true,
		Targets: []targets.Target{
			{
				TargetID: string(targets.MySQL),
				Type:     targets.MySQL,
				DSN:      "your_username:your_password@tcp(hostname:3306)/db_name",
			},
			{
				TargetID: string(targets.Postgres),
				Type:     targets.Postgres,
				DSN:      "postgres://username:password@localhost:5432/database_name",
			},
			{
				TargetID: string(targets.SQLite) + ":file",
				Type:     targets.SQLite,
				DSN:      "sqlite:/path/to/database.db",
			},
			{
				TargetID: string(targets.SQLite) + ":memory",
				Type:     targets.SQLite,
				DSN:      "sqlite::memory:",
			},
		},
	}

	targetsFileName := tmpDir + string(os.PathSeparator) + "targets.json"
	targetsCfg := viper.New()
	targetsCfg.SetConfigName(targetsFileName)
	targetsCfg.Set("includeTargetID", expectedTargets.IncludeTargetID)
	targetsCfg.Set("targets", expectedTargets.Targets)

	err = targetsCfg.WriteConfigAs(targetsFileName)
	if err != nil {
		t.Fatal("failed writing targets: ", err)
	}

	actualTargets, err := targets.FromFile(targetsFileName)
	if err != nil {
		t.Fatal("targets load failed: ", err)
	}
	if diff := cmp.Diff(expectedTargets, *actualTargets, test.TargetsCmpOpts()); diff != "" {
		t.Fatal(test.Mismatch("targets file: ", diff))
	}
}
