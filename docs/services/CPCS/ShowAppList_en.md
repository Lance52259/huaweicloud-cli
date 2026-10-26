# ShowAppList

This API is used to query the application list.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    optional    string    query    Application name.
  --limit
    optional    integer    query    Number of returned records. The default value is **10**.
  --offset
    optional    integer    query    Index position. The query starts from the next data record specified by **offset**. The default value is **0**.
  --sort_dir
    optional    string    query    Sorting direction, which can be:
    - **DESC**: descending order (default)
    - **ASC**: ascending order
  --sort_key
    optional    string    query    Sorting attribute, which can be:
    - **create_time**: Time when the application was created (default)
  --vpc_name
    optional    string    query    VPC name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowAppList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowAppList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "vpc_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowAppList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of applications that meet the conditions.
  result.[N].app_id
    string    Application ID.
  result.[N].app_name
    string    Application name.
  result.[N].vpc_id
    string    ID of the VPC to which the application belongs.
  result.[N].vpc_name
    string    Name of the VPC to which the application belongs.
  result.[N].subnet_id
    string    ID of the subnet in the VPC to which the application belongs.
  result.[N].subnet_name
    string    Subnet of the VPC to which the application belongs.
  result.[N].domain_id
    string    Account ID.
  result.[N].description
    string    Application description.
  result.[N].create_time
    integer    UNIX timestamp when the application is created, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "app_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "app_name": "test",
      "create_time": "1702181694618",
      "description": "Financial system",
      "domain_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "subnet_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "subnet_name": "subnet-bc37(192.168.0.0/24)",
      "vpc_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "vpc_name": "vpc-test"
    },
    {
      "app_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcc4",
      "app_name": "test1",
      "create_time": "1702181694618",
      "description": "IT system",
      "domain_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "subnet_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "subnet_name": "subnet-bc28(192.168.0.0/24)",
      "vpc_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "vpc_name": "vpc-test1"
    }
  ],
  "total_num": 20
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
