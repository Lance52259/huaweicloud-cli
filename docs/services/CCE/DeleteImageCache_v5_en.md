# DeleteImageCache

This API is used to delete an image cache.

- Service: CCE (CCE)
- API Version: v5
- Request: `DELETE /v5/imagecaches/{{image_cache_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --image_cache_id
    required    string    path    **Details**:
    Image cache ID
    **Constraints**:
    None
    **Options**:
    Image cache IDs
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CCE DeleteImageCache/v5 --cli-profile=profileName --image_cache_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  image_cache.name
    string    Image cache name
  image_cache.id
    string    Image cache ID
  image_cache.created_at
    string    Image cache creation timestamp
  image_cache.images.[N]
    array<string>    List of container images in an image cache
  image_cache.image_cache_size
    integer    Size of the disk for an image cache, in GiB
  image_cache.retention_days
    integer    **Details**:
    The validity period of an image cache. If this parameter is not specified or the value is **0**, the image cache is permanently valid. After the validity period expires, the image cache will expire automatically and be deleted.
    **Constraints**:
    None
    **Options**:
    0 to 10000
    **Default value**:
    0
  image_cache.building_config.cluster
    string    **Details**:
    UID of a CCE Autopilot cluster where a temporary pod is started for creating an image cache
    **Constraints**:
    The CCE Autopilot cluster version must be v1.28.8-r0 or v1.31.4-r0 or later.
    **Options**:
    N/A
    **Default value**:
    N/A
  image_cache.building_config.image_pull_secrets.[N]
    array<string>    **Details**:
    Access credential for downloading the cached images. The value is a secret of the kubernetes.io/dockerconfigjson type, in the format of {secretNamespace}:{secretName}.
    **Constraints**:
    None
    **Options**:
    Secret of the kubernetes.io/dockerconfigjson type, which is in the format of {secretNamespace}:{secretName}
    Example: "default:default-secret"
    **Default value**:
    N/A
  image_cache.status
    string    **Details**:
    Status of an image cache
    **Constraints**:
    None
    **Options**:
    - **Available**: The image cache is available.
    - **Unavailable**: The image cache is abnormal or has expired and cannot be used.
    - **Creating**: The image cache is being created.
    - **Deleting**: The image cache is being deleted.
    - **Failed**: The image cache failed to be created.
    **Default value**:
    N/A
  image_cache.message
    string    Error message indicating that an image cache fails to be created or is abnormal
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "image_cache": {
    "building_config": {
      "cluster": "c271e39f-1a6e-4d3d-8fa8-2a36329c68d2",
      "image_pull_secrets": [
        "default:secret1",
        "default:secret2",
        "kube-system:secret3"
      ]
    },
    "created_at": "2024-11-25 06:32:34.923248 +0000 UTC",
    "id": "c271e39e-1a6e-4d3d-8fa8-2a36329c68d2",
    "image_cache_size": 25,
    "images": [
      "centos:latest",
      "busybox:latest"
    ],
    "name": "test-imagecache",
    "retention_days": 7,
    "status": "Deleting"
  }
}
```
### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
