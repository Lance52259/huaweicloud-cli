# ImportMqsInstanceTopic

This API is used to import topics.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --mode
    optional    string    query    Mode for importing topics.
     - **AddNew**: full import.
     - **Merge**: incremental import.
    
     The default value is **AddNew**.
  --prefix
    optional    string    query    Prefix of an application name.
    
     If a prefix is carried, the prefix is added to the existing application name to form a new application name. Then, the topic is imported based on the new application name.
  --upload_file_name
    required    file    formData    List of topics to be imported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ImportMqsInstanceTopic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ImportMqsInstanceTopic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "upload_file_name": "path/to/file"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "mode": "value",
    "prefix": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ImportMqsInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
