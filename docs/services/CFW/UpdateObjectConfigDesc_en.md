# UpdateObjectConfigDesc

This API is used to update the object configuration description.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/config/object/description`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    body    Member description.
  --fw_instance_id
    optional    string    body    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --item_id
    optional    string    body    Address group member ID, which can be obtained by calling the [API for querying address group members](ListAddressItems.xml). Find the value in **data.records.item_id** (The period [.] is used to separate different levels of objects). Service group member ID, which can be obtained by calling the [API for querying the service group member list](ListServiceItems.xml). Find the value in **data.records.item_id** (The period [.] is used to separate different levels of objects). Domain name ID. It can be obtained by calling the [API for querying the domain name list under a domain name group](ListDomains.xml). Find the value in **data.records.domain_address_id** (The period [.] is used to separate different levels of objects).
  --set_id
    optional    string    body    Address group ID, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects). Service group ID, which can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects). Domain name group ID, which can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  --type
    optional    string    body    Group type: **ADDR_SET** (address group), **SERV_SET** (service group), **DOMAIN_SET** (domain name group), or **URL_SET** (URL group).
```

## Examples

1. Run `hcloud CFW UpdateObjectConfigDesc --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateObjectConfigDesc --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "fw_instance_id": "value",
    "item_id": "value",
    "set_id": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CFW UpdateObjectConfigDesc --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    Member ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "0eac72c9-da3e-4386-b2f2-eb7dbc37d25f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
