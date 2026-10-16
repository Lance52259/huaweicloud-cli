# ListEndpoints

This API is used to obtain the list of endpoints.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/endpoints`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fuzzy_name
    optional    string    query    Name of the endpoint. It is used for fuzzy match.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --name
    optional    string    query    Name of the endpoint.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --sort
    optional    string    query    Sorting mode of the query results.
  --subnet_id
    optional    string    query    Subnet ID for endpoint query.
  --type
    optional    string    query    Type of the endpoint.
  --vpc_id
    optional    string    query    VPC ID of the endpoint.
```

## Examples

1. Run `hcloud EG ListEndpoints --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListEndpoints --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort": "value",
    "subnet_id": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud EG ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  size
    integer    Number of records displayed on the current page.
  items.[N].id
    string    ID of the endpoint.
  items.[N].name
    string    Name of the endpoint.
  items.[N].vpc_id
    string    ID of the VPC to which the endpoint belongs.
  items.[N].subnet_id
    string    ID of the subnet to which the endpoint belongs.
  items.[N].domain
    string    Access domain name.
  items.[N].description
    string    Description.
  items.[N].status
    string    Status of the endpoint.
  items.[N].error_info.error_code
    string    Error code.
  items.[N].error_info.error_detail
    string    Error details.
  items.[N].error_info.error_msg
    string    Error message.
  items.[N].type
    string    Type of the endpoint.
  items.[N].scalable
    boolean    Whether the endpoint is accessible.
  items.[N].created_time
    string    UTC time when the endpoint is created.
  items.[N].updated_time
    string    UTC time when the endpoint is updated.
  items.[N].endpoints.[N].endpoint_service_id
    string    Service ID of the endpoint.
  items.[N].endpoints.[N].endpoint_service_name
    string    Service name of the endpoint.
  items.[N].endpoints.[N].marker_id
    string    Packet ID of the endpoint.
  items.[N].endpoints.[N].id
    string    Node ID of the endpoint.
  items.[N].endpoints.[N].ip
    string    Node IP address of the endpoint.
  items.[N].endpoints.[N].created_time
    string    Time when the endpoint is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
