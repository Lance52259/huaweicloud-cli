# ListYmls

This API is used to obtain the parameter configuration list of the current cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/ymls/template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
```

## Examples

```bash
hcloud CSS ListYmls/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configurations
    object    Cluster parameter configuration list. The **key** value in the object is subject to the actual situation. The **value** has the following attributes:
    - **id**: parameter ID.
    - **key**: parameter name.
    - **value**: parameter value.
    - **defaultValue**: parameter default value.
    - **regex**: parameter constraint.
    - **desc**: parameter description.
    - **type**: parameter type description.
    - **moduleDesc**: parameter function description.
    - **modifyEnable**: whether a parameter can be modified. **true**: The value can be changed. **false**: The value cannot be changed.
    - **enableValue**: parameter value that can be changed.
    - **fileName**: name of the file where parameters exist. The default value is **elasticsearch.yml**.
    - **version**: version information.
    - **descENG**: parameter description.
    - **moduleDescENG**: parameter function description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": {
    "http.cors.allow-credentials": {
      "defaultValue": "false",
      "desc": "Indicates whether to return **Access-Control-Allow-Credentials** in the header during cross-domain access. The value is of the Boolean type and can be **true** or **false**.",
      "descENG": "Whether to return the Access-Control-Allow-Credentials of the header during cross-domain access. The value is a Boolean value and the options are true and false.",
      "enableValue": "true,false",
      "fileName": "elasticsearch.yml",
      "id": "b462d13c-294b-4e0f-91d3-58be2ad02b99",
      "key": "http.cors.allow-credentials",
      "modifyEnable": "true",
      "moduleDesc": "Cross-domain access",
      "moduleDescENG": "Cross-domain Access",
      "regex": "^(true|false)$",
      "type": "Boolean",
      "value": "false",
      "version": null
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
