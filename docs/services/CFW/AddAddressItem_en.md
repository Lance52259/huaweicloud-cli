# AddAddressItem

This API is used to add a member to an address group.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/address-items`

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
  --set_id
    required    string    body    Address group ID, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  --address_items.[N].address
    optional    string    body    IP address.
  --address_items.[N].address_type
    optional    integer    body    Address type: **0** (IPv4), **1** (IPv6).
  --address_items.[N].description
    optional    string    body    Address group member description.
```

## Examples

1. Run `hcloud CFW AddAddressItem --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW AddAddressItem --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "address_items": [
      {
        "address": "value",
        "address_type": 1,
        "description": "value"
      }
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
hcloud CFW AddAddressItem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.items.[N].id
    string    ID of an address group member.
  data.covered_ip.[N].ip
    string    IP address
  data.covered_ip.[N].covered_Ip
    string    Covered IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "covered_ip": [],
    "items": [
      {
        "id": "65cb47fc-e666-4af4-8c2c-1fbd2f4b1eae"
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200001",
  "error_msg": "Empty parameter."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
