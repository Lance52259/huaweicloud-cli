# ListDedicatedHostAllTypes

Query the list of dedicated host types.

- Service: DeH (DeH)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/dedicated-host-types`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    -
  --flavor
    optional    string    query    -
  --host_type
    optional    string    query    -
  --limit
    optional    string    query    -
  --marker
    optional    string    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DeH ListDedicatedHostAllTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DeH ListDedicatedHostAllTypes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "flavor": "value",
    "host_type": "value",
    "limit": "value",
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DeH ListDedicatedHostAllTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dedicated_host_types.[N].host_type
    string    Specifies the DeH type.
  dedicated_host_types.[N].vcpus
    integer    Specifies the number of available vCPUs for the DeH type.
  dedicated_host_types.[N].cores
    integer    cores of DeH Type.
  dedicated_host_types.[N].sockets
    integer    sockets of DeH Type.
  dedicated_host_types.[N].memory
    integer    memory of DeH Type.
  dedicated_host_types.[N].supported_flavors.[N]
    array<string>    DeH flavor list.
  dedicated_host_types.[N].category
    string    Category of  the DeH type.
  dedicated_host_types.[N].availability_zone_offerings.[N].availability_zone
    string    -
  dedicated_host_types.[N].availability_zone_offerings.[N].status
    string    -
  page_info.next_marker
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
