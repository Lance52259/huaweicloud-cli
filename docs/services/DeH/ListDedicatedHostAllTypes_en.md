# ListDedicatedHostAllTypes

Query the list of dedicated host types.

- Service: DeH (DeH)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/dedicated-host-types`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DeH ListDedicatedHostAllTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DeH ListDedicatedHostAllTypes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DeH ListDedicatedHostAllTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
