# ShowAppAccessKeyList

This API is used to query the AK list of an application.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/apps/{{app_id}}/access-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    Application ID.
  --key_name
    optional    string    query    AK name.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowAppAccessKeyList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowAppAccessKeyList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value"
  },
  "query": {
    "key_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowAppAccessKeyList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].access_key_id
    string    AK ID.
  result.[N].key_name
    string    AK name.
  result.[N].access_key
    string    Access key (AK).
  result.[N].app_name
    string    Name of the application to which the AK belongs.
  result.[N].status
    string    AK status.
  result.[N].create_time
    integer    UNIX timestamp when the application is created, in ms.
  result.[N].download_time
    integer    Download time.
  result.[N].is_downloaded
    boolean    Whether to download.
  result.[N].is_imported
    boolean    Whether to import.
  total_num
    integer    Number of keys that meet the conditions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "access_key": "string",
      "access_key_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "app_name": "test_app",
      "create_time": 1702181694618,
      "is_downloaded": true,
      "is_imported": false,
      "key_name": "test",
      "status": "enable"
    }
  ],
  "total_num": 20
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
