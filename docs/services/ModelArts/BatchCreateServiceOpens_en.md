# BatchCreateServiceOpens

This API is used to enable dependent services such as AOM, CCE, CES, and SWR-EE by one click. This API is applicable to the following scenarios: When you use ModelArts for the first time or need to enable dependent services in batches, you can use this API to enable multiple dependent services with one click. The prerequisites for using this interface are that the user has logged in to the system, has the corresponding operation rights, and the account balance is sufficient. After one-click service provisioning is performed, the system automatically enables the specified dependent services for you. After the services are enabled, you can use them properly. If the user does not have the operation permission, the account balance is insufficient, or the service fails to be enabled, the interface returns the corresponding error information.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/services/batch-open`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_list.[N].service_name
    optional    string    body    **Parameter Explanation**: Service code.
    **Constraints and Limitations**: Not applicable.
    **Value Range**: Length limited to 64 characters.
    **Default Value**: Not applicable.
```

## Examples

```bash
hcloud ModelArts BatchCreateServiceOpens --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  service_list.[N].service_name
    string    **Parameter Explanation**: Service code.
    **Value Range**: Length limited to 64 characters.
  service_list.[N].status
    boolean    **Parameter Explanation**: Service activation status.
    **Value Range**: Not applicable.
          - true: Activated.
          - false: Not activated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "service_list": [
    {
      "service_name": "aom",
      "status": true
    },
    {
      "service_name": "cce",
      "status": false
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
