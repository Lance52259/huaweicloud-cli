# ListAssetFile

This API is used to obtain the associated files of a specified asset on ModelArts.
It is used when you need to view or search for file resources of an asset. Before using this API, ensure that you have the project access permission and know the ID of the target asset. If the asset does not exist or you do not have the required permissions, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/assets/{{asset_id}}/resources/file-path`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_id
    required    string    path    **Parameter description**: asset ID.
    **Constraints**: 1 to 36 characters, including letters, digits, underscores (_), and hyphens (-).
    **Value range**: N/A
    **Default value**: N/A
  --max_keys
    optional    integer    query    **Definition**: The maximum number of objects returned in lexicographical order. The value is specified by **max_keys**.
    **Constraints**: 1-1,000
    **Range**: N/A
    **Default Value**: **1,000**
  --prefix
    optional    string    query    **Definition**: Specify a prefix when listing objects in a bucket. When this parameter is specified, only objects whose names contain the specified prefix are returned.
    **Constraints**: The value can contain 1 to 1,024 characters.
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListAssetFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListAssetFile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "asset_id": "value",
    "project_id": "value"
  },
  "query": {
    "max_keys": 1,
    "prefix": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListAssetFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  contents.[N].owner.id
    string    **Definition**: Domain ID of the object owner.
    **Range**: N/A
  contents.[N].owner.display_name
    string    **Definition**: Object owner name.
    **Range**: N/A
  contents.[N].etag
    string    **Definition**: 128-bit MD5 digest of the Base64-encoded object. ETag is the unique identifier of the object content. It can be used to determine whether the object content is changed. For example, when an object is uploaded, its ETag value is **A**, but when it is downloaded, its ETag value is **B**, this indicates that the object content changes. The ETag is a hash of the object. The ETag reflects changes only to the object content, rather than its metadata. An uploaded object or copied object has a unique ETag after being encrypted with MD5.
    **Constraints**: If the object is encrypted on the server side, the ETag value is not the MD5 digest of the object, but the unique identifier calculated through server-side encryption.
    **Range**: The value is a string of 32 characters.
  contents.[N].type
    string    **Definition**: Object type.
    **Constraints**: This parameter is returned for non-normal objects.
    **Range**: N/A
  contents.[N].key
    string    **Definition**: Object name. An object is uniquely identified by an object name in a bucket. An object name is a complete path of the object that does not contain the bucket name.
    **Range**: The value must be greater than 0 and contain at most 1,024 characters.
  contents.[N].last_modified
    string    **Definition**: Time when an object was last modified, in UTC.
    **Constraints**: The value must be in the ISO8601 date format.
    **Range**: N/A
  contents.[N].size
    integer    **Definition**: Object size, in bytes.
    **Range**: 0 to 48.8 TB, in bytes.
  contents.[N].storage_class
    string    **Definition**: Object storage type.
    **Range**: N/A
  is_truncated
    boolean    **Definition**: Whether the returned result list is truncated. The value **true** indicates that not all results are returned. The value **false** indicates that all results are returned.
    **Range**: **true** or **false**
  marker
    string    **Definition**: Specify an identifier as the start position for listing objects in a bucket. Objects are returned in the lexicographic order of object names following the identifier.
    **Range**: The value must be greater than 0 and contain at most 1,024 characters.
  next_marker
    string    **Definition**: Last object in the returned list. This parameter is returned when not all the objects are listed. In subsequent requests, you can set **Marker** to the value of this parameter to list the remaining objects.
    **Range**: The value must be greater than 0 and contain at most 1,024 characters.
  max_keys
    integer    **Definition**: The maximum number of objects returned in lexicographical order. The value is specified by **max_keys**.
    **Range**: 1 to 1,000
  bucket_name
    string    **Definition**: Bucket name of the request.
    **Constraints**: A bucket name must be unique across all accounts and regions.
    A bucket name:
    Can contain 3 to 63 characters and must start with a digit or letter. Only lowercase letters, digits, hyphens (-), and periods (.) are allowed.
    Cannot be an IP address.
    Cannot start or end with a hyphen (-) or period (.).
    Cannot contain two consecutive periods (..), for example, **my..bucket**.
    Cannot contain a period (.) and a hyphen (-) adjacent to each other, for example, **my-.bucket** or **my.-bucket**.
    If you repeatedly create buckets with the same name in the same region, no error will be reported and the bucket properties comply with those set in the first creation request.
    **Range**: N/A
  prefix
    string    **Definition**: Specify a prefix when listing objects in a bucket. When this parameter is specified, only objects whose names contain the specified prefix are returned.
    **Range**: N/A
  common_prefixes.[N]
    array<string>    **Definition**: Specify the prefix list when listing objects in a bucket. When this parameter is specified, only objects whose names contain the specified prefix are returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bucket_name": "string",
  "common_prefixes": [
    "string"
  ],
  "contents": [
    {
      "etag": "string",
      "key": "string",
      "last_modified": "string",
      "owner": {
        "display_name": "string",
        "id": "string"
      },
      "size": 12041,
      "storage_class": "string",
      "type": "string"
    }
  ],
  "is_truncated": false,
  "marker": "string",
  "max_keys": 1000,
  "next_marker": "string",
  "prefix": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
