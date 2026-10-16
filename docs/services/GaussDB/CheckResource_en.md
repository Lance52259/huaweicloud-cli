# CheckResource

This API is used to pre-check resources.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/resource-check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --action
    required    string    body    Check type.
    - **createInstance**: pre-checking resources during instance creation
    - **createReadonlyNode**: pre-checking resources during read replica creation
    - **resizeFlavor**: pre-checking resources during instance specification change
  --resource.availability_zone
    optional    string    body    AZ code.
  --resource.availability_zone_mode
    optional    string    body    AZ type. The value can be **single** or **multi**. This parameter is mandatory when **action** is set to **createInstance**.
  --resource.enterprise_project_id
    optional    string    body    Enterprise project ID. This parameter is mandatory when **action** is set to **createInstance**.
  --resource.flavor_ref
    optional    string    body    Specification code. This parameter is mandatory when **action** is set to **createInstance** or **resizeFlavor**.
  --resource.instance_id
    optional    string    body    Instance ID. This parameter is mandatory when **action** is set to **createReadonlyNode** or **resizeFlavor**.
  --resource.instance_num
    optional    integer    body    Number of instances. This parameter is mandatory when **action** is set to **createInstance**.
  --resource.mode
    optional    string    body    Instance type. Currently, only the cluster type is supported. This parameter is mandatory when **action** is set to **createInstance**.
  --resource.node_num
    optional    integer    body    Number of nodes. This parameter is mandatory when **action** is set to **createInstance** or **createReadonlyNode**.
  --resource.subnet_id
    optional    string    body    Subnet ID. This parameter is mandatory when **action** is set to **createInstance**.
```

## Examples

1. Run `hcloud GaussDB CheckResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CheckResource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "resource": {
      "availability_zone": "value",
      "availability_zone_mode": "value",
      "enterprise_project_id": "value",
      "flavor_ref": "value",
      "instance_id": "value",
      "instance_num": 1,
      "mode": "value",
      "node_num": 1,
      "subnet_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CheckResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    boolean    Result.
    - **true**: The check is passed.
    - **false**: The check fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
