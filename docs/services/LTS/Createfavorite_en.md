# Createfavorite

Creating a log collection

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/lts/favorite`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --favorite_resource_id
    required    string    body    Favorite resource ID.
  --favorite_resource_type
    required    string    body    Favorite resource type.
  --is_global
    required    boolean    body    Indicates whether to support globalization. The value must be true. Otherwise, favorites cannot be created.
  --log_group_id
    required    string    body    Log group ID.
  --log_stream_id
    required    string    body    Log stream ID.
  --eps_id
    optional    string    body    Enterprise project ID.
  --log_group_name
    optional    string    body    Log Group Name
  --log_stream_name
    optional    string    body    Log Stream Name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS Createfavorite --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS Createfavorite --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "eps_id": "value",
    "favorite_resource_id": "value",
    "favorite_resource_type": "value",
    "is_global": true,
    "log_group_id": "value",
    "log_group_name": "value",
    "log_stream_id": "value",
    "log_stream_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS Createfavorite --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "create_time": 1669018970929,
  "eps_id": "0",
  "favorite_resource_id": "f2fb0a2d-d4cd-4bc9-ac12-93c6d255883c",
  "favorite_resource_type": "LOG_STREAM",
  "is_global": true,
  "log_group_id": "d91fff37-9d10-47f1-85de-c2840724908f",
  "log_group_name": "lts-group-sgq1",
  "log_stream_id": "f2fb0a2d-d4cd-4bc9-ac12-93c6d255883c",
  "log_stream_name": "lts-topic-Sun Guoqing test",
  "project_id": "2a473356cca5487f8373be891bffc1cf"
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.0603",
    "details": "group or stream not exist"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
