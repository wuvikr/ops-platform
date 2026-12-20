package feature_test

import (
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHostsTableHasExpectedColumnsAndConstraints(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	exists, err := schema.HasTable(ctx, "hosts")
	if err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Fatal("hosts table does not exist after migrations")
	}

	columns, err := schema.Columns(ctx, "hosts")
	if err != nil {
		t.Fatal(err)
	}

	type wantColumn struct {
		name          string
		typ           string
		nullable      bool
		hasDefault    bool
		autoIncrement bool
	}
	wantColumns := []wantColumn{
		{name: "id", typ: "bigint", hasDefault: true, autoIncrement: true},
		{name: "hostname", typ: "character varying(255)"},
		{name: "ip", typ: "character varying(45)"},
		{name: "status", typ: "character varying(255)"},
		{name: "environment", typ: "character varying(255)"},
		{name: "os", typ: "character varying(255)", nullable: true},
		{name: "owner", typ: "character varying(255)", nullable: true},
		{name: "business_line", typ: "character varying(255)", nullable: true},
		{name: "notes", typ: "text", nullable: true},
		{name: "created_at", typ: "timestamp(6) without time zone", nullable: true},
		{name: "updated_at", typ: "timestamp(6) without time zone", nullable: true},
	}
	if len(columns) != len(wantColumns) {
		t.Fatalf("hosts has %d columns, want %d: %+v", len(columns), len(wantColumns), columns)
	}
	for i, want := range wantColumns {
		got := columns[i]
		if got.Name != want.name {
			t.Errorf("column %d is %q, want %q", i, got.Name, want.name)
		}
		if got.Type != want.typ {
			t.Errorf("column %q has type %q, want %q", want.name, got.Type, want.typ)
		}
		if got.Nullable != want.nullable {
			t.Errorf("column %q nullable = %t, want %t", want.name, got.Nullable, want.nullable)
		}
		if (got.Default != nil) != want.hasDefault {
			t.Errorf("column %q has default %v, want hasDefault=%t", want.name, got.Default, want.hasDefault)
		}
		if got.AutoIncrement != want.autoIncrement {
			t.Errorf("column %q auto-increment = %t, want %t", want.name, got.AutoIncrement, want.autoIncrement)
		}
	}

	indexes, err := schema.Indexes(ctx, "hosts")
	if err != nil {
		t.Fatal(err)
	}

	type wantIndex struct {
		name    string
		columns []string
		unique  bool
		primary bool
	}
	wantIndexes := []wantIndex{
		{name: "hosts_business_line_index", columns: []string{"business_line"}},
		{name: "hosts_environment_index", columns: []string{"environment"}},
		{name: "hosts_hostname_unique", columns: []string{"hostname"}, unique: true},
		{name: "hosts_ip_unique", columns: []string{"ip"}, unique: true},
		{name: "hosts_pkey", columns: []string{"id"}, unique: true, primary: true},
		{name: "hosts_status_index", columns: []string{"status"}},
	}
	if len(indexes) != len(wantIndexes) {
		t.Fatalf("hosts has %d indexes, want %d: %+v", len(indexes), len(wantIndexes), indexes)
	}
	for i, want := range wantIndexes {
		got := indexes[i]
		if got.Name != want.name || !slices.Equal(got.Columns, want.columns) || got.Unique != want.unique || got.Primary != want.primary {
			t.Errorf("index %d = %+v, want %+v", i, got, want)
		}
	}
}

func TestHostFactoryCreatesHostWithTimestamps(t *testing.T) {
	client := tests.New(t)

	before := time.Now().UTC().Add(-time.Second)
	host := client.Create(factories.Host)
	after := time.Now().UTC().Add(time.Second)

	if host.ID <= 0 {
		t.Fatalf("created host has ID %d, want a positive ID", host.ID)
	}
	if host.Hostname == "" || host.IP == "" {
		t.Fatalf("created host has empty hostname %q or ip %q", host.Hostname, host.IP)
	}
	if host.Status != models.HostStatusOnline {
		t.Errorf("factory default status = %q, want online", host.Status)
	}
	if host.Environment != models.HostEnvironmentDev {
		t.Errorf("factory default environment = %q, want dev", host.Environment)
	}
	if host.CreatedAt.IsZero() || host.UpdatedAt.IsZero() {
		t.Fatalf("created_at = %v, updated_at = %v, want both filled automatically", host.CreatedAt, host.UpdatedAt)
	}
	if host.CreatedAt.Before(before) || host.CreatedAt.After(after) {
		t.Errorf("created_at = %v, want between %v and %v", host.CreatedAt, before, after)
	}
	if host.UpdatedAt.Before(before) || host.UpdatedAt.After(after) {
		t.Errorf("updated_at = %v, want between %v and %v", host.UpdatedAt, before, after)
	}

	client.AssertDatabaseHas("hosts", db.Values{
		"id":          host.ID,
		"hostname":    host.Hostname,
		"ip":          host.IP,
		"status":      "online",
		"environment": "dev",
	})
}

func TestHostFactoryStatesApplyOfflineAndProd(t *testing.T) {
	client := tests.New(t)

	offline := client.Create(factories.Host.State(factories.HostOffline))
	if offline.Status != models.HostStatusOffline {
		t.Errorf("HostOffline status = %q, want offline", offline.Status)
	}

	prod := client.Create(factories.Host.State(factories.HostProd))
	if prod.Environment != models.HostEnvironmentProd {
		t.Errorf("HostProd environment = %q, want prod", prod.Environment)
	}

	both := client.Create(factories.Host.State(factories.HostOffline, factories.HostProd))
	if both.Status != models.HostStatusOffline || both.Environment != models.HostEnvironmentProd {
		t.Errorf("combined state = (%q, %q), want (offline, prod)", both.Status, both.Environment)
	}
	client.AssertDatabaseHas("hosts", db.Values{
		"id":          both.ID,
		"status":      "offline",
		"environment": "prod",
	})
}

func TestHostFactoryGeneratesDistinctHostnamesAndIPs(t *testing.T) {
	client := tests.New(t)

	// More than one /24 so the shared IP pool has to move on to a new range.
	hosts := client.CreateMany(260, factories.Host)

	seenHostnames := make(map[string]bool, len(hosts))
	seenIPs := make(map[string]bool, len(hosts))
	for _, host := range hosts {
		if seenHostnames[host.Hostname] {
			t.Errorf("factory repeated hostname %q", host.Hostname)
		}
		seenHostnames[host.Hostname] = true

		if seenIPs[host.IP] {
			t.Errorf("factory repeated ip %q", host.IP)
		}
		seenIPs[host.IP] = true

		if _, err := netip.ParseAddr(host.IP); err != nil {
			t.Errorf("factory produced invalid ip %q: %v", host.IP, err)
		}
	}
}

func TestHostDatabaseRejectsDuplicateHostname(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	existing := client.Create(factories.Host)
	duplicate := client.Make(factories.Host, func(host *models.Host) {
		host.Hostname = existing.Hostname
	})
	if duplicate.IP == existing.IP {
		t.Fatalf("factory gave the second host the same IP %q; hostname must be the only conflict", duplicate.IP)
	}

	err := model.Create(ctx, &duplicate)
	if err == nil {
		t.Fatal("a second host with an existing hostname was inserted, want the unique constraint to reject it")
	}
	if !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate hostname failed as %v (%v), want a unique violation", db.FailureOf(err), err)
	}
	if !strings.Contains(err.Error(), "hosts_hostname_unique") {
		t.Errorf("duplicate hostname error %q does not name the hostname unique constraint", err)
	}
	client.AssertDatabaseCount("hosts", 1)
}

func TestHostDatabaseRejectsDuplicateIP(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	existing := client.Create(factories.Host)
	duplicate := client.Make(factories.Host, func(host *models.Host) {
		host.IP = existing.IP
	})
	if duplicate.Hostname == existing.Hostname {
		t.Fatalf("factory gave the second host the same hostname %q; ip must be the only conflict", duplicate.Hostname)
	}

	err := model.Create(ctx, &duplicate)
	if err == nil {
		t.Fatal("a second host with an existing ip was inserted, want the unique constraint to reject it")
	}
	if !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate ip failed as %v (%v), want a unique violation", db.FailureOf(err), err)
	}
	if !strings.Contains(err.Error(), "hosts_ip_unique") {
		t.Errorf("duplicate ip error %q does not name the ip unique constraint", err)
	}
	client.AssertDatabaseCount("hosts", 1)
}

func TestHostDatabaseRejectsUnknownStatusAndEnvironment(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	t.Run("status", func(t *testing.T) {
		host := client.Make(factories.Host, func(host *models.Host) {
			host.Status = models.HostStatus("decommissioned")
		})

		err := model.Create(ctx, &host)
		if err == nil {
			t.Fatal("a host with status \"decommissioned\" was inserted, want the status check constraint to reject it")
		}
		if got := db.FailureOf(err); got != db.CheckViolation {
			t.Fatalf("unknown status failed as %v (%v), want a check violation", got, err)
		}
		if !strings.Contains(err.Error(), "hosts_status_check") {
			t.Errorf("unknown status error %q does not name the status check constraint", err)
		}
	})

	t.Run("environment", func(t *testing.T) {
		host := client.Make(factories.Host, func(host *models.Host) {
			host.Environment = models.HostEnvironment("qa")
		})

		err := model.Create(ctx, &host)
		if err == nil {
			t.Fatal("a host with environment \"qa\" was inserted, want the environment check constraint to reject it")
		}
		if got := db.FailureOf(err); got != db.CheckViolation {
			t.Fatalf("unknown environment failed as %v (%v), want a check violation", got, err)
		}
		if !strings.Contains(err.Error(), "hosts_environment_check") {
			t.Errorf("unknown environment error %q does not name the environment check constraint", err)
		}
	})

	client.AssertDatabaseCount("hosts", 0)
}

func TestHostDatabaseAcceptsEveryDeclaredEnumValue(t *testing.T) {
	client := tests.New(t)

	statuses := []models.HostStatus{
		models.HostStatusOnline,
		models.HostStatusOffline,
		models.HostStatusMaintenance,
	}
	for _, status := range statuses {
		host := client.Create(factories.Host, func(host *models.Host) {
			host.Status = status
		})
		client.AssertDatabaseHas("hosts", db.Values{"id": host.ID, "status": string(status)})
	}

	environments := []models.HostEnvironment{
		models.HostEnvironmentProd,
		models.HostEnvironmentStaging,
		models.HostEnvironmentDev,
	}
	for _, environment := range environments {
		host := client.Create(factories.Host, func(host *models.Host) {
			host.Environment = environment
		})
		client.AssertDatabaseHas("hosts", db.Values{"id": host.ID, "environment": string(environment)})
	}

	client.AssertDatabaseCount("hosts", len(statuses)+len(environments))
}

func TestHostNullableFieldsStoreNullAndReadBackNil(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	empty := client.Create(factories.Host, func(host *models.Host) {
		host.OS = nil
		host.Owner = nil
		host.BusinessLine = nil
		host.Notes = nil
	})

	client.AssertDatabaseHas("hosts", db.Values{
		"id":            empty.ID,
		"os":            nil,
		"owner":         nil,
		"business_line": nil,
		"notes":         nil,
	})

	loaded, err := model.Find[models.Host](ctx, empty.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.OS != nil || loaded.Owner != nil || loaded.BusinessLine != nil || loaded.Notes != nil {
		t.Fatalf("nullable columns read back as os=%v owner=%v business_line=%v notes=%v, want all nil",
			loaded.OS, loaded.Owner, loaded.BusinessLine, loaded.Notes)
	}

	filled := client.Create(factories.Host)
	loadedFilled, err := model.Find[models.Host](ctx, filled.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loadedFilled.OS == nil || loadedFilled.Owner == nil || loadedFilled.BusinessLine == nil || loadedFilled.Notes == nil {
		t.Fatalf("nullable columns read back as os=%v owner=%v business_line=%v notes=%v, want the stored values",
			loadedFilled.OS, loadedFilled.Owner, loadedFilled.BusinessLine, loadedFilled.Notes)
	}
	if *loadedFilled.OS != *filled.OS || *loadedFilled.Owner != *filled.Owner ||
		*loadedFilled.BusinessLine != *filled.BusinessLine || *loadedFilled.Notes != *filled.Notes {
		t.Errorf("nullable columns did not round-trip: got (%q, %q, %q, %q), want (%q, %q, %q, %q)",
			*loadedFilled.OS, *loadedFilled.Owner, *loadedFilled.BusinessLine, *loadedFilled.Notes,
			*filled.OS, *filled.Owner, *filled.BusinessLine, *filled.Notes)
	}
}

func TestHostQueriesFilterByStatusEnvironmentBusinessLineAndHostname(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	createHost := func(hostname string, status models.HostStatus, environment models.HostEnvironment, businessLine *string) {
		client.Create(factories.Host, func(host *models.Host) {
			host.Hostname = hostname
			host.Status = status
			host.Environment = environment
			host.BusinessLine = businessLine
		})
	}
	createHost("web-01.example.com", models.HostStatusOnline, models.HostEnvironmentProd, new("电商"))
	createHost("web-02.example.com", models.HostStatusOffline, models.HostEnvironmentProd, new("电商"))
	createHost("db-01.example.com", models.HostStatusOnline, models.HostEnvironmentStaging, new("支付"))
	createHost("cache-01.example.com", models.HostStatusMaintenance, models.HostEnvironmentDev, nil)

	t.Run("status", func(t *testing.T) {
		hosts, err := model.Query[models.Host]().
			WhereEq("status", models.HostStatusOnline).
			Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		assertHostnames(t, hosts, "web-01.example.com", "db-01.example.com")
	})

	t.Run("environment", func(t *testing.T) {
		hosts, err := model.Query[models.Host]().
			WhereEq("environment", models.HostEnvironmentProd).
			Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		assertHostnames(t, hosts, "web-01.example.com", "web-02.example.com")
	})

	t.Run("business line", func(t *testing.T) {
		hosts, err := model.Query[models.Host]().
			WhereEq("business_line", "电商").
			Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		assertHostnames(t, hosts, "web-01.example.com", "web-02.example.com")
	})

	t.Run("exact hostname", func(t *testing.T) {
		hosts, err := model.Query[models.Host]().
			WhereEq("hostname", "web-01.example.com").
			Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		assertHostnames(t, hosts, "web-01.example.com")
	})

	t.Run("hostname contains", func(t *testing.T) {
		hosts, err := model.Query[models.Host]().
			WhereContains("hostname", "web").
			Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		assertHostnames(t, hosts, "web-01.example.com", "web-02.example.com")
	})

	t.Run("hostname contains ignores case", func(t *testing.T) {
		hosts, err := model.Query[models.Host]().
			WhereContains("hostname", "WEB").
			Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		assertHostnames(t, hosts, "web-01.example.com", "web-02.example.com")
	})

	t.Run("combined filters", func(t *testing.T) {
		hosts, err := model.Query[models.Host]().
			WhereEq("environment", models.HostEnvironmentProd).
			WhereEq("status", models.HostStatusOnline).
			WhereContains("hostname", "web").
			Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		assertHostnames(t, hosts, "web-01.example.com")
	})
}

func assertHostnames(t *testing.T, hosts []models.Host, want ...string) {
	t.Helper()

	got := make([]string, len(hosts))
	for i, host := range hosts {
		got[i] = host.Hostname
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("query returned hostnames %v, want %v", got, want)
	}
}
