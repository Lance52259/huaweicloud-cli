# UpdateImageGroup

This API is used to update the label and description of a mirror group. This API is applicable to the following scenarios: You can use this API to modify the image description or image tag. The prerequisite for using this interface is that the mirroring group exists and the user has the update permission. After the update is complete, the configuration file of the mirror group is displayed. If the mirror group does not exist, the user does not have the permission to perform operations, or the mirror is being used, the interface returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/images/group/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Parameter Description**: Image group ID. The ID format is a universally unique identifier (Universally Unique Identifier, UUID for short).
    **Constraints and Limitations**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --read_me
    optional    string    body    **Definition**: Overview of the updated mirror group.
    **Constraints**: N/A
    **Range**: The length limit is 30,000 characters.
    **Default Value**: N/A
  --tags.[N].key
    optional    string    body    **Definition**: key
    **Constraints**: A maximum of 20 tag keys are supported.
    **Range**: The maximum length of a key is 128 characters.
    **Default Value**: null。
  --tags.[N].value
    optional    string    body    **Definition**: key
    **Constraints**: A maximum of 20 tag keys are supported.
    **Range**: The maximum length of a key is 255 characters.
    **Default Value**: null。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts UpdateImageGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts UpdateImageGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "read_me": "1111122233test",
    "tags": [
      {
        "key": "test11111",
        "value": "wswsws"
      }
    ]
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts UpdateImageGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Definition**: Image name.
    **Range**: N/A
  create_at
    integer    **Definition**: UTC time when the image is created, accurate to millisecond.
    **Range**: N/A
  namespace
    string    **Definition**: SWR organization to which the image belongs.
    **Range**: N/A
  update_at
    integer    **Definition**: Time (UTC) when the image was last updated, accurate to millisecond.
    **Range**: N/A
  version_count
    integer    **Definition**: Number of image versions.
    **Range**: N/A
  description
    string    **Definition**: Image description.
    **Range**: N/A
  read_me
    string    **Definition**: Image guide.
    **Range**: N/A
  icon_name
    string    **Definition**: Image icon name.
    **Range**: N/A
  id
    string    **Definition**: Image id.
    **Range**: N/A
  swr_instance_name
    string    **Definition**: Image repository name of the SWR enterprise edition.
    **Range**: N/A
  swr_instance_id
    string    **Definition**: Image repository ID of the SWR enterprise edition.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_at": 1773668206040,
  "description": "custome_image",
  "icon_name": "Docker",
  "id": "0679184a-c22a-4326-b94d-011224ada4a4",
  "name": "pytorch",
  "namespace": "image_dev",
  "read_me": "read_me_test",
  "update_at": 1773668206040,
  "version_count": 1
}
```
### Successful response example (HTTP 204)

```json
{}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
