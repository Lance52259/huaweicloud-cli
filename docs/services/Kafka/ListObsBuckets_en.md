# ListObsBuckets

This API is used to query the list of OBS buckets.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v1.0/dms/obs/buckets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud Kafka ListObsBuckets --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].responseHeaders
    object    **Definition**
    Response headers.
  [N].originalHeaders
    object    **Definition**
    Original response headers.
  [N].statusCode
    integer    **Definition**
    Status code.
    **Range**
    N/A
  [N].bucketName
    string    **Definition**
    Bucket name.
    **Range**
    N/A
  [N].owner
    object    **Definition**
    Bucket owner information.
  [N].creationDate
    integer    **Definition**
    Time when the bucket was created.
    **Range**
    N/A
  [N].location
    string    **Definition**
    Region where the bucket is located.
    **Range**
    N/A
  [N].clustertype
    string    **Definition**
    Cluster type.
    **Range**
    N/A
  [N].storageClass
    string    **Definition**
    Storage type.
    **Range**
    N/A
  [N].metadata
    object    **Definition**
    Metadata.
  [N].acl
    string    **Definition**
    Bucket ACL policy.
    **Range**
    N/A
  [N].bucketStorageClass
    string    **Definition**
    Bucket storage class.
    **Range**
    - **STANDARD**: Standard
    - **WARM**: OBS Infrequent Access
    - **COLD**: Archive
    - **DEEP_ARCHIVE**: Deep Archive storage (limited OBT)
  [N].bucketType
    string    **Definition**
    Bucket type.
    **Range**
    N/A
  [N].requestId
    string    **Definition**
    Request ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "acl": null,
    "bucketName": "test",
    "bucketStorageClass": "STANDARD",
    "bucketType": "OBJECT",
    "clustertype": "",
    "creationDate": 1597993512727,
    "location": "xx-xxx-xx",
    "metadata": {},
    "originalHeaders": {},
    "owner": {},
    "requestId": "8abfa7b372160bfd017216560af83e6e",
    "responseHeaders": {},
    "statusCode": 200,
    "storageClass": null
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
