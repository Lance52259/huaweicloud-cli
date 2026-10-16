# ListObsBuckets

This API is used to obtain the list of OBS buckets.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/subscriptions/obsbuckets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --sort
    optional    string    query    Sorting mode of the query results.
```

## Examples

```bash
hcloud EG ListObsBuckets --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  size
    integer    Number of records displayed on the current page.
  items.[N].responseHeaders
    object    Response header.
  items.[N].originalHeaders
    object    Request header.
  items.[N].statusCode
    integer    Status.
  items.[N].bucketName
    string    Bucket name.
  items.[N].owner.displayName
    string    Label of the bucket.
  items.[N].owner.id
    string    Domain ID (account ID).
  items.[N].creationDate
    string    Time when the bucket is created.
  items.[N].location
    string    Location of the bucket.
  items.[N].storageClass
    object    Storage class of the object.
  items.[N].metadata
    object    Bucket metadata.
  items.[N].acl
    object    Bucket ACL.
  items.[N].bucketStorageClass
    object    Storage class of the bucket.
  items.[N].bucketType
    string    Bucket type.
  items.[N].requestId
    string    Request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
