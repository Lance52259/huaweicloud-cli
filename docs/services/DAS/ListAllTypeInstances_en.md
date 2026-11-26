# ListAllTypeInstances

Query all types of instance list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/all-type-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cur_page
    optional    integer    query    Page number
  --engine_type
    optional    string    query    Database engine type
  --id
    optional    string    query    Instance ID
  --name
    optional    string    query    Instance name
  --network_type
    optional    string    query    Database source type
  --per_page
    optional    integer    query    Number of records per page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListAllTypeInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListAllTypeInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "engine_type": "value",
    "id": "value",
    "name": "value",
    "network_type": "value",
    "per_page": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListAllTypeInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Instance ID
  instances.[N].name
    string    Instance name
  instances.[N].status
    string    Instance status
  instances.[N].type
    string    Instance type
  instances.[N].enterprise_project_id
    string    Enterprise project ID
  instances.[N].engine_type
    string    Database engine type
  instances.[N].engine_version
    string    engine version
  instances.[N].port
    string    port
  instances.[N].region
    string    region
  instances.[N].nodes.[N].id
    string    Node ID
  instances.[N].nodes.[N].name
    string    Node name
  instances.[N].nodes.[N].status
    string    Node status
  instances.[N].nodes.[N].role
    string    Node role
  instances.[N].nodes.[N].private_ip
    string    private IP
  instances.[N].nodes.[N].public_ip
    string    public IP
  instances.[N].nodes.[N].group_id
    string    group ID
  instances.[N].nodes.[N].group_name
    string    group name
  instances.[N].network_type
    string    Database source type
  instances.[N].related_instance.[N].id
    string    Instance ID
  instances.[N].related_instance.[N].type
    string    Instance type
  instances.[N].related_instance.[N].name
    string    Instance name
  total_count
    integer    total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
