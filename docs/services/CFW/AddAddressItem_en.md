# AddAddressItem

This API is used to add a member to an address group.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/address-items`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW AddAddressItem --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW AddAddressItem --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "address_items": [
      {
        "address": "string",
        "address_type": 0,
        "description": "string"
      }
    ],
    "set_id": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW AddAddressItem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
