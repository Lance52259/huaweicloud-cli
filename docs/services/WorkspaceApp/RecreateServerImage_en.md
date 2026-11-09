# RecreateServerImage

Creates an Application Streaming image.
* This operation is supported only by instances that are running properly or do not have ongoing image tasks.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image-servers/{{server_id}}/actions/recreate-image`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of the image instance.
  --name
    required    string    body    Image name. Requirements:
    * Cannot start or end with a space.
    * Contains 1 to 128 characters.
    * Only the following characters are allowed: letters, digits, hyphens (-), periods (.), underscores (_), and spaces.
  --description
    optional    string    body    Image description. Requirements:
    * Cannot start with a space.
    * Contains 0 to 1,024 characters.
    * Contains only letters and digits.
    * Carriage return characters and angle brackets (< and >) are not supported.
  --enterprise_project_id
    optional    string    body    **⚠: This attribute is reserved and no value is required. Currently, the image product belongs to the **default** enterprise project by default.**
    ID of the enterprise project to which the image belongs. The default value is the **default** enterprise project.
    For details about how to obtain enterprise project IDs and enterprise project characteristics, see [Enterprise Center Overview](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0123692049.html).
  --execute_sysprep
    optional    boolean    body    Whether to perform system encapsulation.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp RecreateServerImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp RecreateServerImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "Windows Server 2016 OpenOffice",
    "enterprise_project_id": "0",
    "execute_sysprep": true,
    "name": "Windows Server 2016 OpenOffice"
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp RecreateServerImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "697354472828968960"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
