# CreateDiagnosisTask

This API is used to diagnose a specific DCS instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/diagnosis`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --begin_time
    required    string    body    Diagnosis start time, which is a UNIX timestamp (ms).
  --end_time
    required    string    body    Diagnosis end time, which is a UNIX timestamp (ms).
  --node_ip_list.[N]
    optional    array<string>    body    IP addresses of diagnosed nodes. By default, all nodes are diagnosed.
     Query methods for an instance that is not the read/write splitting type:
     - Method 1: See [Viewing Instance Details] (https://support.huaweicloud.com/en-us/usermanual-dcs/dcs-ug-0312016.html).
     - Method 2: Call the API for [Querying Details About a Specified Instance] (https://support.huaweicloud.com/en-us/api-dcs/ShowInstance.html).
    
     Query method for a read/write splitting instance: Call the API for [Querying Details of Shards and Replicas] (https://support.huaweicloud.com/en-us/api-dcs/ListGroupReplicationInfo.html#ListGroupReplicationInfo__response_InstanceReplicationListInfo).
```

## Examples

1. Run `hcloud DCS CreateDiagnosisTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS CreateDiagnosisTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "begin_time": "value",
    "end_time": "value",
    "node_ip_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS CreateDiagnosisTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  report_id
    string    Report ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "report_id": "716c9cca-8ce2-4a89-b3db-7cee209d6379"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
