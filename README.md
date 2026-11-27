# Changedetection.io Prometheus Exporter
[![GitHub Release](https://img.shields.io/github/v/release/schaermu/changedetection.io-exporter)](https://github.com/schaermu/changedetection.io-exporter/releases/)
[![golangci-lint](https://github.com/schaermu/changedetection.io-exporter/actions/workflows/golangci-lint.yml/badge.svg)](https://github.com/schaermu/changedetection.io-exporter/actions/workflows/golangci-lint.yml) [![tests](https://github.com/schaermu/changedetection.io-exporter/actions/workflows/test.yml/badge.svg)](https://github.com/schaermu/changedetection.io-exporter/actions/workflows/test.yml) [![coverage](https://github.com/schaermu/changedetection.io-exporter/wiki/coverage.svg)](https://raw.githack.com/wiki/schaermu/changedetection.io-exporter/coverage.html)

This application exports the latest prices of watches configured inside a [changedetection.io](https://changedetection.io) instance as prometheus-compatible metrics. Additionally, the exporter exposes metrics regarding scraping statistics and certain system information in order to enable system monitoring as well.

- Exposes price metrics for restock_diff watches and for watches whose snapshot is a JSON `@type: Offer`.
- Exposes scrape metrics to monitor performance of your watches.
- Monitor instance metrics like queue size, uptime or overdue watches.
- Visualize watches with the same name (but different sources) to compare price developments.

If you feel something is missing, feel free to open up an issue or (even better) a pull request!

## Installation
The recommended way to run the exporter is as a part of your docker-compose stack or as a pod on your k8s cluster. Of course, you can also run it directly as a binary on your host, you have to manually compile this one yourself though.

### Docker (with docker-compose)
```yaml
services:
  changedection-exporter:
    image: ghcr.io/schaermu/changedetection.io-exporter:latest
    container_name: changedetection-exporter
    restart: unless-stopped
    environment:
      - CDIO_API_BASE_URL=http://changedetection:5000
      - CDIO_API_KEY=...
    depends_on:
      changedetection:
        condition: service_started
```
This example assumes that you have started an instance of changedetection.io within the same docker network reachable via hostname `changedetection` and didn't change the default port of 5000.

### Kubernetes
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: changedetection-exporter
stringData:
  api-key: "..."
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: changedetection-exporter
spec:
  replicas: 1
  selector:
    matchLabels:
      app: changedetection-exporter
  template:
    metadata:
      labels:
        app: changedetection-exporter
    spec:
      containers:
        - name: exporter
          image: ghcr.io/schaermu/changedetection.io-exporter:latest
          env:
            - name: CDIO_API_BASE_URL
              value: http://changedetection:5000
            - name: CDIO_API_KEY
              valueFrom:
                secretKeyRef:
                  name: changedetection-exporter
                  key: api-key
                  optional: true
          ports:
            - name: metrics
              containerPort: 9123
          livenessProbe:
            httpGet:
              path: /healthz
              port: metrics
          readinessProbe:
            httpGet:
              path: /healthz
              port: metrics
          securityContext:
            runAsNonRoot: true
            runAsUser: 65532
            runAsGroup: 65532
            readOnlyRootFilesystem: true
            allowPrivilegeEscalation: false
          resources:
            requests:
              cpu: 10m
              memory: 32Mi
            limits:
              memory: 64Mi
---
apiVersion: v1
kind: Service
metadata:
  name: changedetection-exporter
  annotations:
    prometheus.io/scrape: "true"
    prometheus.io/port: "9123"
spec:
  type: ClusterIP
  selector:
    app: changedetection-exporter
  ports:
    - name: metrics
      port: 9123
      targetPort: metrics
```
This example assumes changedetection.io is reachable in the same namespace via the service name `changedetection` on port 5000.

The exporter is configured using the following environment variables:
|Environment Variable|Default value|Mandatory?|
|---|---|---|
|`CDIO_API_BASE_URL`|-|yes|
|`CDIO_API_KEY`|-|no|
|`CDIO_API_TIMEOUT`|`10s`|no|
|`PORT`|`9123`|no|
|`LOG_LEVEL`|`info`|no|

For all scenarios, setting the `CDIO_API_BASE_URL` environment variable is mandatory, and the exporter will exit on startup if it is missing. `CDIO_API_KEY` is only needed if API authentication is enabled in changedetection.io; without it, requests are sent without an `x-api-key` header. `CDIO_API_TIMEOUT` is a Go duration (e.g. `30s`); `0` disables the timeout.

## Usage
Metrics can be access by requesting the path `/metrics` using the exporter's hostname and its configured port (or the default one of 9123).

An example Grafana dashboard is available at [`examples/grafana-dashboard.json`](examples/grafana-dashboard.json).

If you want to read those metrics into Prometheus or VictoriaMetrics, you have to configure a scraper like this:

```yml
scrape_configs:
  - job_name: "changedetection"
    static_configs:
      - targets: ["changedetection-exporter:9123"]
```
The exporter always exposes whether the changedetection.io API could be queried:
|Metric name|Labels|Type|Description|
|---|---|---|---|
|`changedetectionio_up`|-|Gauge|Whether the last query of the changedetection.io API was successful (1) or not (0)|

If you haven't got any watches registered on your changedetection.io instance, you will additionally get the system metrics read in:
|Metric name|Labels|Type|Description|
|---|---|---|---|
|`changedetectionio_system_uptime`|`version`|Gauge|Instance system uptime|
|`changedetectionio_system_watch_count`|`version`|Gauge|Instance watch count|
|`changedetectionio_system_overdue_watch_count`|`version`|Gauge|Instance overdue watch count|
|`changedetectionio_system_queue_size`|`version`|Gauge|Instance queue size|
|`changedetectionio_system_checking_now`|`version`|Gauge|Number of watches currently being checked|
|`changedetectionio_system_fetch_workers`|`version`|Gauge|Number of configured fetch workers|
|`changedetectionio_system_tag_count`|`version`|Gauge|Number of tags (groups)|
|`changedetectionio_system_all_paused`|`version`|Gauge|Whether all watches are paused globally (1) or not (0)|
|`changedetectionio_system_all_muted`|`version`|Gauge|Whether notifications are muted globally (1) or not (0)|
|`changedetectionio_system_new_version_available`|`version`|Gauge|Whether a newer changedetection.io version is available (1) or not (0)|

The label `version` contains the running version of changedetection.io (i.e. 0.45.6). The metrics `checking_now`, `fetch_workers`, `tag_count`, `all_paused`, `all_muted` and `new_version_available` are only exposed if the instance reports them (newer changedetection.io versions).

If you have any watches registered, you will additionally get the following metrics for each of those:
|Metric name|Labels|Type|Description|
|---|---|---|---|
|`changedetectionio_watch_check_count`|`uuid`,`title`,`source`|Counter|Number of checks for a watch|
|`changedetectionio_watch_fetch_time`|`uuid`,`title`,`source`|Gauge|Time it took to fetch the watch|
|`changedetectionio_watch_notification_alert_count`|`uuid`,`title`,`source`|Counter|Number of notification alerts for a watch|
|`changedetectionio_watch_last_check_status`|`uuid`,`title`,`source`|Gauge|Status of the last check for a watch|
|`changedetectionio_watch_last_changed_timestamp_seconds`|`uuid`,`title`,`source`|Gauge|Unix timestamp of the last detected change (0 if no change yet)|
|`changedetectionio_watch_last_checked_timestamp_seconds`|`uuid`,`title`,`source`|Gauge|Unix timestamp of the last check (0 if never checked)|
|`changedetectionio_watch_history_snapshot_count`|`uuid`,`title`,`source`|Gauge|Number of history snapshots stored for a watch|
|`changedetectionio_watch_paused`|`uuid`,`title`,`source`|Gauge|Whether a watch is paused (1) or not (0)|
|`changedetectionio_watch_notification_muted`|`uuid`,`title`,`source`|Gauge|Whether notifications of a watch are muted (1) or not (0)|
|`changedetectionio_watch_last_error`|`uuid`,`title`,`source`|Gauge|Whether the last check of a watch failed (1) or not (0)|
|`changedetectionio_watch_consecutive_filter_failures`|`uuid`,`title`,`source`|Gauge|Number of consecutive checks in which the watch's filter was not found|
|`changedetectionio_watch_price`|`uuid`,`title`,`source`,`currency`|Gauge|Current price of the watch|
|`changedetectionio_watch_last_price`|`uuid`,`title`,`source`,`currency`|Gauge|Price before the most recent price change (restock_diff watches only)|
|`changedetectionio_watch_in_stock`|`uuid`,`title`,`source`|Gauge|Whether the product is in stock (1) or not (0) (restock_diff watches only)|

**IMPORTANT**: the price metrics are ONLY exposed for watches that provide price information: either through the state of the `restock_diff` processor, or through the latest snapshot of a `text_json_diff` watch, which has to be a JSON object (with the attribute `@type` set to `Offer`). `changedetectionio_watch_last_check_status` is only exported if the API provides it (newer changedetection.io versions no longer do).

The label `uuid` is the unique id of the watch in changedetection.io. The label `title` contains the title of the watch, falling back to the page title and then the URL if no title is set. The label `source` contains the **host-part** of the monitored URL (i.e. www.foobar.org, so including the subdomain). The label `currency` is the currency of the price.

## Contributing
There are two ways you can build and run the exporter locally: using the binary build or a docker image. For both options, there are `Makefile` targets:
```bash
# clean artifacts, run tests and build binary
$ make

# clean artifacts, compile and run binary
$ make run

# create a docker image (see note below)
$ make docker
```

**IMPORTANT**: before running the docker build, you have to bootstrap the multi-platform build system in docker by running `docker buildx create --name multi-builder --bootstrap --use`.

To run the tests, you can leverage `Makefile` targets as well:
```bash
# run tests
$ make tests

# run tests with code coverage output (coverage.html)
$ make cover

# run tests in watch mode to re-run on all code-changes
$ make watch
```
