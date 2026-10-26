# ListRouteTables

This API is used to query all route tables of the tenant submitting the request. The route tables are filtered based on the filtering condition.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/routetables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    Route table ID, which can be used to filter the route table with the specified ID
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --subnet_id
    optional    string    query    Subnet ID, which can be used to filter the route table associated with the subnet
  --vpc_id
    optional    string    query    VPC ID, which can be used to filter the route tables of the corresponding VPC
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListRouteTables/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListRouteTables/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListRouteTables/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  routetables.[N].id
    string    Route table ID.
    
    The value must be in standard UUID format.
  routetables.[N].name
    string    Route table name.
    
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  routetables.[N].default
    boolean    Whether the route table is the default one.
    
    The value can be true (default route table) or false (custom route table).
  routetables.[N].subnets.[N].id
    string    ID of the subnet associated with the route table.
  routetables.[N].tenant_id
    string    Project ID
  routetables.[N].vpc_id
    string    ID of the VPC that is associated with the route table.
  routetables.[N].description
    string    Route table description.
    
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  routetables.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  routetables.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "routetables": [
    {
      "default": false,
      "description": "abc",
      "id": "3d42a0d4-a980-4613-ae76-a2cddecff054",
      "name": "routetable-1234",
      "subnets": [
        {
          "id": "8d4ce32f-d68a-4c4c-9f18-c68d8a5c7f2f"
        }
      ],
      "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
      "vpc_id": "ab78be2d-782f-42a5-aa72-35879f6890ff"
    },
    {
      "default": false,
      "description": "abc",
      "id": "3d42a0d4-a980-4613-ae76-a2cddecfff89",
      "name": "routetable-5678",
      "subnets": [
        {
          "id": "8d4ce32f-d68a-4c4c-9f18-c68d8a5c7f2f"
        }
      ],
      "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
      "vpc_id": "ab78be2d-782f-42a5-aa72-35879f667809"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
