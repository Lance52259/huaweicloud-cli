# ListSharerProducts

This interface is used to query the collaboration package list.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/products/sharer`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charge_mode
    optional    string    query    ID of a periodic package. 0 indicates yearly/monthly billing, 1 indicates pay-per-use billing, and 6 indicates one-off billing.
  --is_gpu
    optional    integer    query    Whether the package is a GPU package. **1** indicates a GPU package, and **0** indicates a non-GPU package. The default value is **null**, indicating that all types are queried.
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 0 to 100 and defaults to **100**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --package_type
    optional    string    query    Package series. **user_sharer** indicates a user collaboration package, and **desktop_sharer** indicates a desktop collaboration package.
  --product_id
    optional    string    query    Product ID.
  --share_space_size
    optional    string    query    Number of collaboration parties. Maximum number of collaborative users supported by a package.
```

## Examples

1. Run `hcloud Workspace ListSharerProducts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListSharerProducts --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "charge_mode": "value",
    "is_gpu": 1,
    "limit": 1,
    "offset": 1,
    "package_type": "value",
    "product_id": "value",
    "share_space_size": "value"
  }
}
```

```bash
hcloud Workspace ListSharerProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  products.[N].product_id
    string    Product ID.
  products.[N].is_gpu
    boolean    Whether the specifications are of the GPU type.
  products.[N].descriptions
    string    Product description.
  products.[N].charge_mode
    string    ID of a periodic package. 0 indicates yearly/monthly billing, 1 indicates pay-per-use billing, and 6 indicates one-off billing.
  products.[N].resource_type
    string    Resource flavor.
  products.[N].cloud_service_type
    string    Cloud service code
  products.[N].package_type
    string    Package type.
    - user_sharer: user-based collaborative package
    - desktop_sharer: desktop collaboration package
  products.[N].name.{*}
    string    Product name <Language. Product description in each supported language>.
  products.[N].share_space_size
    integer    Number of collaboration parties. Maximum number of collaborative users supported by a package.
  total_count
    integer    Number of objects.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "products": [
    {
      "charge_mode": "0",
      "cloud_service_type": "hws.service.type.vdi",
      "descriptions": "Collaboration resource | 6 participants | Standard edition",
      "is_gpu": true,
      "package_type": "desktop_sharer",
      "product_id": "workspace.collaborativedesktop.6party.standard",
      "resource_type": "hws.resource.type.collaborativedesktop",
      "share_space_size": "6"
    },
    {
      "charge_mode": "6",
      "cloud_service_type": "hws.service.type.vdi",
      "descriptions": "Subscription by collaboration participants | 1 user",
      "package_type": "user_sharer",
      "product_id": "workspace.collaborativedesktop.collabpartsubusers.1",
      "resource_type": "hws.resource.type.collaborativedesktop"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
