# ListEndpoints

This API is used to query endpoints.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --direction
    required    string    query    Endpoint direction.
    The value can be:
    - **inbound**: indicates an inbound endpoint.
    - **outbound**: indicates an outbound endpoint.
  --limit
    optional    integer    query    **Definition**
    The number of records returned on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    **0** to **500**
    **Default Value**
    500
  --name
    optional    string    query    Endpoint name
  --offset
    optional    integer    query    **Definition**
    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    **Constraints**
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
    **Range**
    0 to 2147483647
    **Default Value**
    0
  --vpc_id
    optional    string    query    ID of the VPC to which the endpoint to be queried belongs
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS ListEndpoints --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListEndpoints --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "direction": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  endpoints.[N].id
    string    Endpoint ID, which is a UUID used to identify the endpoint
  endpoints.[N].name
    string    Endpoint name
  endpoints.[N].direction
    string    Endpoint direction.
    The value can be:
    - **inbound**: indicates an inbound endpoint.
    - **outbound**: indicates an outbound endpoint.
  endpoints.[N].status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  endpoints.[N].vpc_id
    string    ID of the VPC to which the endpoint belongs.
  endpoints.[N].ipaddress_count
    integer    Number of IP addresses of the endpoint
  endpoints.[N].resolver_rule_count
    integer    Number of endpoint rules in the endpoint.
    This parameter is returned only for outbound endpoints.
  endpoints.[N].create_time
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  endpoints.[N].update_time
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  metadata.total_count
    integer    **Definition**
    Number of resources that meet the filter criteria. The number is irrelevant to **limit** or **offset**.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoints": [
    {
      "create_time": "2019-03-27T12:25:43.181",
      "direction": "inbound",
      "id": "ff80808169bf16c70169bf1d02270000",
      "ipaddress_count": 6,
      "name": "poi-666",
      "resolver_rule_count": 0,
      "status": "ACTIVE",
      "update_time": "2019-03-27T12:25:43.181",
      "vpc_id": "02443811-acf1-4c22-8f44-e3adf19f6097"
    },
    {
      "create_time": "2019-03-27T08:05:19.916",
      "direction": "inbound",
      "id": "ff80808169be28130169be2e9dc40004",
      "ipaddress_count": 6,
      "name": "poi-667",
      "resolver_rule_count": 0,
      "status": "ERROR",
      "update_time": "2019-03-27T08:05:19.916",
      "vpc_id": "02443811-acf1-4c22-8f44-e3adf19f6097"
    }
  ],
  "metadata": {
    "total_count": 33
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
