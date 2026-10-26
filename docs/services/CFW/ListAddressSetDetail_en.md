# ListAddressSetDetail

This API is used to query address group details.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/address-sets/{{set_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --set_id
    required    string    path    Address group ID, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --query_address_set_type
    optional    integer    query    Type of the address group to be queried: **0** (user-defined address group), **1** (predefined address group).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListAddressSetDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAddressSetDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "set_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "query_address_set_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListAddressSetDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Address group ID.
  data.name
    string    IP address group name.
  data.description
    string    Address group description.
  data.address_set_type
    integer    Address group type: **0** (user-defined address group), **1** (WAF proxy IP address group), **2** (DDoS back-to-source IP address group), or **3** (NAT64 address group).
  data.address_type
    integer    Address type: **0** (IPv4), **1** (IPv6).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "address_set_type": 0,
    "address_type": 0,
    "description": "",
    "id": "cf18f0b1-0ce7-4eb8-83b6-4b33c8448e16",
    "name": "ABC"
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
