# Monitoring

TeamWERK provides signals but never raises alarms itself. Any monitoring system can read them.

> **Set up at least one external monitor.** Without it, all signals exist but nobody is
> watching. It should run outside the TeamWERK server, so that it still works when the server
> does not.

| Interface | Contents | Access |
|---|---|---|
| `GET /api/healthz` | status and basic signals | public, no personal data |
| `GET /api/metrics` | Prometheus text format | `Authorization: Bearer <METRICS_TOKEN>`; `404` if no token is set |
| stdout → systemd journal | structured JSON logs | on the server |

## Health endpoint

```json
{ "status": "ok", "db": "ok", "disk_free_pct": 42, "scheduler_age_sec": 35 }
```

`status` is `ok` or `degraded`. If the database fails, `db` is `fail` and the response is
HTTP 503. `disk_free_pct` is −1 if unknown, `scheduler_age_sec` is −1 if the scheduler has never
run.

## Metrics

| Metric | Type | Meaning |
|---|---|---|
| `teamwerk_up` | gauge | 1 = process responds |
| `teamwerk_db_up` | gauge | 1 = database reachable |
| `teamwerk_disk_free_ratio` | gauge | free share of the database file system, 0–1, −1 = unknown |
| `teamwerk_mem_free_ratio` | gauge | free share of memory, Linux only |
| `teamwerk_scheduler_age_seconds` | gauge | seconds since the last scheduler run, −1 = never |
| `teamwerk_uptime_seconds` | gauge | process uptime |
| `teamwerk_panics_total` | counter | caught panics in HTTP requests |
| `teamwerk_background_panics_total` | counter | caught panics in background jobs |
| `teamwerk_audit_dropped_total` | counter | activity log entries that were lost |
| `teamwerk_sqlite_wal_bytes` | gauge | size of the SQLite WAL file |
| `teamwerk_sqlite_busy_total` | counter | write conflicts (`SQLITE_BUSY`) in the server process |
| `teamwerk_http_requests_in_flight` | gauge | requests currently being processed |

Counters start at zero whenever the process restarts.

## Suggested alerts

| Signal | Alert when |
|---|---|
| `/api/healthz` | not HTTP 200 |
| `scheduler_age_sec` | over 180 or −1 (cron runs every minute) |
| `teamwerk_panics_total`, `teamwerk_background_panics_total` | increases |
| `disk_free_pct` | below 15 |
| `teamwerk_mem_free_ratio` | below 0.1 |
| `teamwerk_sqlite_busy_total` | `rate([5m]) > 0.05` |
| log `event=sqlite_busy source=scheduler` | more than 5 per hour |
| `teamwerk_sqlite_wal_bytes` | over 50 MB |
| TLS certificate of the domain | expires in under 14 days |

TeamWERK does not collect CPU, network or other host metrics; use an agent for those.
`setup-vps.sh` runs a `setup-monitoring.sh` of your own if you place one next to it.

## Example: external check with PHP

Runs on any web host with cron, for example every two minutes:
`*/2 * * * * php /path/to/teamwerk-monitor.php`. It sends an email on every run while a
problem lasts.

```php
<?php
$HOST      = 'teamwerk.example.org';
$ALERT_TO  = 'admin@example.org';
$DISK_MIN  = 15;   // percent
$SCHED_MAX = 180;  // seconds
$CERT_MIN  = 14;   // days

$alerts = [];

$ctx  = stream_context_create(['http' => ['timeout' => 10, 'ignore_errors' => true]]);
$body = @file_get_contents("https://$HOST/api/healthz", false, $ctx);
$code = 0;
if (isset($http_response_header[0]) && preg_match('#\s(\d{3})\s#', $http_response_header[0], $m)) {
    $code = (int) $m[1];
}
if ($body === false || ($code !== 200 && $code !== 503)) {
    $alerts[] = "healthz not reachable (HTTP $code)";
} else {
    $h     = json_decode($body, true) ?: [];
    $disk  = $h['disk_free_pct'] ?? -1;
    $sched = $h['scheduler_age_sec'] ?? -1;
    if (($h['db'] ?? '') !== 'ok')          $alerts[] = 'database not ok';
    if ($disk >= 0 && $disk < $DISK_MIN)    $alerts[] = "disk: only $disk% free";
    if ($sched < 0)                         $alerts[] = 'scheduler has never run';
    elseif ($sched > $SCHED_MAX)            $alerts[] = "scheduler silent for {$sched}s";
}

$sctx = stream_context_create(['ssl' => ['capture_peer_cert' => true]]);
$sock = @stream_socket_client("ssl://$HOST:443", $e, $es, 10, STREAM_CLIENT_CONNECT, $sctx);
if ($sock) {
    $params = stream_context_get_params($sock);
    $cert   = openssl_x509_parse($params['options']['ssl']['peer_certificate']);
    $days   = (int) (($cert['validTo_time_t'] - time()) / 86400);
    if ($days < $CERT_MIN) $alerts[] = "TLS certificate expires in $days days";
    fclose($sock);
} else {
    $alerts[] = "TLS connection failed: $es";
}

if ($alerts) {
    mail($ALERT_TO, '[TeamWERK] Monitoring alert', "- " . implode("\n- ", $alerts) . "\n\n" . date('c'));
}
```

## Example: Prometheus

```yaml
scrape_configs:
  - job_name: teamwerk
    scheme: https
    metrics_path: /api/metrics
    authorization:
      type: Bearer
      credentials: "<METRICS_TOKEN>"
    static_configs:
      - targets: ["teamwerk.example.org"]
```

## Example: logs with Vector

```toml
[sources.teamwerk_journal]
type = "journald"
include_units = ["teamwerk.service"]

[transforms.parse]
type = "remap"
inputs = ["teamwerk_journal"]
source = '. = parse_json!(.message)'
# Add a sink, and an alert on .event == "panic".
```

Logs contain user IDs. Choose the retention and location of a log service accordingly.

## Check that it works

```bash
curl -s https://teamwerk.example.org/api/healthz
curl -s -H "Authorization: Bearer $METRICS_TOKEN" https://teamwerk.example.org/api/metrics
```

Then point the monitor at a wrong path once and make sure the alert reaches you.
