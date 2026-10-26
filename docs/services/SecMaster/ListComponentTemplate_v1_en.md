# ListComponentTemplate

This API is used to query the list of component templates.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --component_id
    required    string    path    Component ID.
  --workspace_id
    required    string    path    Workspace ID.
  --file_type
    optional    string    query    **Definition**
    File type.
    - **JVM**: JVM configuration file type
    - **LOG4J2**: Log4j2 log configuration file type
    - **YML**: YAML configuration file type
    
    **Constraints**
    N/A
    **Range**
    - **JVM**
    - **LOG4J2**
    - **YML**
    
    **Default Value**
    N/A
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sort_dir
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListComponentTemplate/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListComponentTemplate/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "file_type": "value",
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
hcloud SecMaster ListComponentTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of component templates.
  records.[N].component_id
    string    Component ID.
  records.[N].component_name
    string    Component name.
  records.[N].file_name
    string    File name.
  records.[N].file_path
    string    File path.
  records.[N].file_type
    string    **Definition**
    File type.
    - **JVM** JVM configuration file type.
    - **LOG4J2**: Log4j2 log configuration file type
    - **YML**: YAML configuration file type
    
    **Constraints**
    N/A
    **Range**
    - **JVM**
    - **LOG4J2**
    - **YML**
    
    **Default Value**
    N/A
  records.[N].param
    string    Parameter.
  records.[N].version
    string    Version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "records": [
    {
      "component_id": "1603635xxx1444",
      "component_name": "logstash",
      "file_name": "log4j2.properties",
      "file_type": "LOG4J2",
      "param": "{\"a.type\": \"Console\",\"a.name\": \"json_console_slowlog\"}",
      "version": "1.0.0"
    },
    {
      "component_id": "1603635xxx1444",
      "component_name": "logstash",
      "file_name": "jvm.options",
      "file_type": "JVM",
      "param": "{\"-Xms\": \"2048M\"}",
      "version": "1.0.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
