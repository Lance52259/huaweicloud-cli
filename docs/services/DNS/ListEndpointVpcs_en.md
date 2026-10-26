# ListEndpointVpcs

This API is used to query the VPCs of an endpoint.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/vpcs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    **Definition**
    The number of records returned on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    **0** to **500**
    **Default Value**
    500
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
    optional    string    query    ID of the VPC to be queried.
```

## Examples

```bash
hcloud DNS ListEndpointVpcs --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vpcs.[N].id
    string    VPC ID, which is a UUID used to identify the VPC
  vpcs.[N].inbound_endpoint_count
    integer    Number of inbound endpoints in a VPC
  vpcs.[N].outbound_endpoint_count
    integer    Number of inbound endpoints in a VPC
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
  "metadata": {
    "total_count": 1
  },
  "vpcs": [
    {
      "id": "02443811-acf1-4c22-8f44-e3adf19f6097",
      "inbound_endpoint_count": 32
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
