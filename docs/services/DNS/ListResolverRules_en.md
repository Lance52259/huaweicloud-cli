# ListResolverRules

This API is used to query endpoint rules.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/resolverrules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    optional    string    query    Domain name of the endpoint rule to be queried
  --endpoint_id
    optional    string    query    Endpoint ID
  --id
    optional    string    query    ID of an endpoint rule
  --limit
    optional    integer    query    **Definition**
    The number of records returned on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    **0** to **500**
    **Default Value**
    500
  --marker
    optional    string    query    **Definition**
    The resource ID from which the next page of data should begin in pagination query.
    - When querying the first page, leave this parameter empty.
    - When querying the next page, set this parameter to the ID of the last resource on the previous page.
    
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    optional    string    query    Name of the endpoint rule to be queried
  --offset
    optional    integer    query    **Definition**
    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    **Constraints**
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
    **Range**
    0 to 2147483647
    **Default Value**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS ListResolverRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListResolverRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "value",
    "endpoint_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS ListResolverRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resolver_rules.[N].id
    string    ID of an endpoint rule
  resolver_rules.[N].name
    string    Rule name
  resolver_rules.[N].domain_name
    string    Domain name
  resolver_rules.[N].endpoint_id
    string    ID of the endpoint to which the current rule belongs
  resolver_rules.[N].status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  resolver_rules.[N].rule_type
    string    Rule type. This parameter is reserved. The default value is **FORWARD**.
  resolver_rules.[N].ipaddress_count
    integer    Number of IP addresses in the endpoint rule
  resolver_rules.[N].routers.[N].router_id
    string    ID of the associated VPC.
  resolver_rules.[N].routers.[N].router_region
    string    Region where the associated VPC is located.
  resolver_rules.[N].routers.[N].status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  resolver_rules.[N].create_time
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  resolver_rules.[N].update_time
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  links.self
    string    **Definition**
    The link to the current page.
    **Range**
    N/A
  links.next
    string    **Definition**
    The link to the next page.
    **Range**
    N/A
  metadata.total_count
    integer    **Definition**
    Number of resources that meet the filter criteria. The number is irrelevant to **limit** or **offset**.
    **Range**
    N/A
  page_info.next_marker
    string    **Definition**
    Marker of the next page
    **Range**
    N/A
  page_info.previous_marker
    string    **Definition**
    Marker of the previous page
    **Range**
    N/A
  page_info.current_count
    integer    **Definition**
    Page size
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metadata": {
    "total_count": 33
  },
  "resolver_rules": [
    {
      "create_time": "2020-10-18T12:27:31.448",
      "domain_name": "www.example.com",
      "endpoint_id": "8a36f60a753badb401753bade3400001",
      "id": "8a36f60a753badb401753bade3400002",
      "ipaddress_count": 0,
      "name": "rule-xxx",
      "routers": [
        {
          "router_id": "ff7bd47f-3f12-4f24-a078-e6064abaa670",
          "router_region": "NetworkService",
          "status": "ACTIVE"
        },
        {
          "router_id": "ff7bd47f-3f12-4f24-a078-e6064abaa671",
          "router_region": "NetworkService",
          "status": "ACTIVE"
        }
      ],
      "rule_type": "FORWARD",
      "status": "ACTIVE",
      "update_time": "2020-10-18T12:27:31.448"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
