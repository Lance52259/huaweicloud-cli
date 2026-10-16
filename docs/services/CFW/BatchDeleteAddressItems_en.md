# BatchDeleteAddressItems

This API is used to delete address group members in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/address-items`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --address_item_ids.[N]
    required    array<string>    body    List of address group member IDs. Address group member IDs can be obtained by calling the [API for querying address group members](ListAddressItems.xml). Find the value in **data.records.item_id** (The period [.] is used to separate different levels of objects).
  --set_id
    required    string    body    Address group ID, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
```

## Examples

1. Run `hcloud CFW BatchDeleteAddressItems --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW BatchDeleteAddressItems --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "address_item_ids": [
      {}
    ],
    "set_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW BatchDeleteAddressItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<string>    ID list of the address group members to be deleted in batches.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "d072ad2e-033c-40a9-b0b5-751f9c2943a6"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
