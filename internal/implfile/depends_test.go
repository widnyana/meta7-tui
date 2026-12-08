package implfile

import (
	"reflect"
	"testing"
)

const dependsImpl = "## Units\n\n- a_cfg: create config\n- p_driver: driver change\n- p_lib: status lib\n- p_cli: cli (depends on p_lib, p_driver)\n- p_slim: opt-ins\n- p_docs: docs (depends on all)\n- p_gate: test.sh and drift check\n"

var dependsIDs = []string{"impl95", "a_cfg", "p_driver", "p_lib", "p_cli", "p_slim", "p_docs", "p_gate"}

func TestDependsOnNamedAndAll(t *testing.T) {
	deps := DependsOn(dependsImpl, dependsIDs)
	if !reflect.DeepEqual(deps["p_cli"], []string{"p_lib", "p_driver"}) {
		t.Fatalf("p_cli = %v", deps["p_cli"])
	}
	if len(deps["p_docs"]) != 5 {
		t.Fatalf("p_docs = %v", deps["p_docs"])
	}
	if len(deps["p_gate"]) != 6 {
		t.Fatalf("gate without deps follows every earlier unit: %v", deps["p_gate"])
	}
	if _, ok := deps["p_lib"]; ok {
		t.Fatalf("p_lib has no dependencies: %v", deps["p_lib"])
	}
}

func TestDependsOnIgnoresUnknownNamesAndSelf(t *testing.T) {
	deps := DependsOn("- x: thing (depends on ghost, x, y)\n- y: other\n", []string{"x", "y"})
	if !reflect.DeepEqual(deps["x"], []string{"y"}) {
		t.Fatalf("ghost and self must be dropped: %v", deps)
	}
	deps = DependsOn("- y: other\n- x: thing (depends on ghost and y)\n", []string{"x", "y"})
	if !reflect.DeepEqual(deps["x"], []string{"y"}) {
		t.Fatalf("deps = %v", deps)
	}
}

func TestDependsOnWithoutUnitsIsEmpty(t *testing.T) {
	if got := DependsOn("prose only\n", dependsIDs); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}
