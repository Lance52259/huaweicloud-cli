# UpdateObjectConfigDesc

This API is used to update the object configuration description.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/config/object/description`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateObjectConfigDesc --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateObjectConfigDesc --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "fw_instance_id": "string",
    "item_id": "string",
    "set_id": "string",
    "type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW UpdateObjectConfigDesc --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
