# ModifyCluster

This API is used to modify cluster configuration

- Service: CDM (CDM)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/cluster/modify/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Request language
  --cluster_id
    required    string    path    Cluster ID
  --autoOff
    optional    boolean    body    Whether to enable auto shutdown.
  --autoRemind
    optional    boolean    body    Whether to enable message notification.
  --email
    optional    string    body    Email address for receiving notifications. A maximum of 20 values can be entered. Use commas (,) to separate multiple email addresses.
  --phoneNum
    optional    string    body    Phone numbers for receiving notifications. A maximum of 20 values can be entered. Use commas (,) to separate multiple email addresses.
  --scheduleBootOff
    optional    boolean    body    Whether to enable scheduled startup/shutdown.
  --scheduleBootTime
    optional    string    body    Time for scheduled startup of a CDM cluster. The CDM cluster starts at this time every day.
  --scheduleOffTime
    optional    string    body    Time for scheduled shutdown of a CDM cluster. The CDM cluster shuts down directly at this time every day.
```

## Examples

1. Run `hcloud CDM ModifyCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM ModifyCluster --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "autoOff": true,
    "autoRemind": true,
    "email": "value",
    "phoneNum": "value",
    "scheduleBootOff": true,
    "scheduleBootTime": "value",
    "scheduleOffTime": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CDM ModifyCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
