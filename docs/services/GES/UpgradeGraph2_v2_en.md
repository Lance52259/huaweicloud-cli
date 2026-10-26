# UpgradeGraph2

This API is used to upgrade a graph. The GES version is periodically upgraded. You can upgrade your graphs as required.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/upgrade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --upgrade_version
    required    string    body    Target version, which must be later than the current version
  --force_upgrade
    optional    boolean    body    Whether to upgrade forcibly. The value is true or false, and the default value is false.
```

## Examples

```bash
hcloud GES UpgradeGraph2/v2 --cli-profile=profileName --project_id=value --graph_id=value --upgrade_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of an asynchronous job
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "f99f60f1-bba6-4cde-bd1a-ff4bdd1fd500000168232"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.8011",
  "error_msg": "graph [demo] is not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
