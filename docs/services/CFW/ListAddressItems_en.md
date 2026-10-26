# ListAddressItems

This API is used to query members in an address group.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/address-items`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --set_id
    required    string    query    Address group ID, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  --address
    optional    string    query    IP address
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --key_word
    optional    string    query    Keyword, including the name or part of the description of an address group member.
  --query_address_set_type
    optional    integer    query    Type of the address group to be queried: **0** (user-defined address group), **1** (predefined address group).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListAddressItems --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAddressItems --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address": "value",
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "key_word": "value",
    "limit": 1,
    "offset": 1,
    "query_address_set_type": 1,
    "set_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListAddressItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.offset
    integer    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  data.limit
    integer    Number of records displayed on each page. The value ranges from 1 to 1024.
  data.total
    integer    Total number of address group members.
  data.set_id
    string    Address group ID.
  data.records.[N].item_id
    string    ID of an address group member.
  data.records.[N].name
    string    Name of an address group member.
  data.records.[N].description
    string    Description.
  data.records.[N].address_type
    integer    Address type: **0** (IPv4), **1** (IPv6).
  data.records.[N].address
    string    Address information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 10,
    "offset": 0,
    "records": [
      {
        "address": "1.1.1.1",
        "address_type": 0,
        "description": "",
        "item_id": "294fab71-34bf-4858-a380-8f7530e1c816"
      }
    ],
    "set_id": "8773c082-2a6c-4529-939a-edc28ef1a67c",
    "total": 1
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200005",
  "error_msg": "Object not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
