# UpdatePublicKibanaWhitelist

This API is used to modify the Kibana access permission by modifying the Kibana whitelist.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/publickibana/whitelist/update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose Kibana access permission you want to modify.
  --white_list
    required    string    body    Whitelisted IP addresses or network segments that can access Kibana. Separate them with commas (,), and each IP address or network segment must be unique.
```

## Examples

```bash
hcloud CSS UpdatePublicKibanaWhitelist/v1 --cli-profile=profileName --project_id=value --cluster_id=value --white_list=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
