# ListSecurityRuleStatus

Obtain current cluster communication security authorization status

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/security-rule/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
```

## Examples

```bash
hcloud MRS ListSecurityRuleStatus/v2 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Obtaining communication security authorization status details
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "normal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
