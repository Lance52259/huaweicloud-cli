# CreateImageCache

This API is used to create an image cache. During the creation, a temporary pod is started for the image cache in the specified cluster. After the image cache is created, you can use it to greatly reduce the time required for downloading the container images during workload creation and quickly start the containers. A tenant can create a maximum of 50 image caches.

- Service: CCE (CCE)
- API Version: v5
- Request: `POST /v5/imagecaches`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --building_config.cluster
    required    string    body    **Details**:
    UID of a CCE Autopilot cluster where a temporary pod is started for creating an image cache
    **Constraints**:
    The CCE Autopilot cluster version must be v1.28.8-r0 or v1.31.4-r0 or later.
    **Options**:
    N/A
    **Default value**:
    N/A
  --images.[N]
    required    array<string>    body    **Details**:
    Names of the cached container images. The image name must be the same as the value of Spec.Containers[*].Image in the pod.
    **Constraints**:
    None
    **Options**:
    Container image name, which can contain a maximum of 1,024 characters
    **Default value**:
    N/A
  --name
    required    string    body    **Details**:
    Image cache name
    **Constraints**:
    None
    **Options**:
    Enter 1 to 128 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, and hyphens (-) are allowed. The image cache name must be unique.
    **Default value**:
    N/A
  --building_config.image_pull_secrets.[N]
    optional    array<string>    body    **Details**:
    Access credential for downloading the cached images. The value is a secret of the kubernetes.io/dockerconfigjson type, in the format of {secretNamespace}:{secretName}.
    **Constraints**:
    None
    **Options**:
    Secret of the kubernetes.io/dockerconfigjson type, which is in the format of {secretNamespace}:{secretName}
    Example: "default:default-secret"
    **Default value**:
    N/A
  --image_cache_size
    optional    integer    body    **Details**:
    Size of the disk for an image cache, in GiB. The cached objects are the decompressed image files. The image cache size should be greater than or equal to three times the total size of all container images in the image cache.
    **Constraints**:
    None
    **Options**:
    20 to 400
    **Default value**:
    20
  --retention_days
    optional    integer    body    **Details**:
    The validity period of an image cache. If this parameter is not specified or the value is **0**, the image cache is permanently valid. After the validity period expires, the image cache will expire automatically and be deleted.
    **Constraints**:
    None
    **Options**:
    0 to 10000
    **Default value**:
    0
```

## Examples

1. Run `hcloud CCE CreateImageCache/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateImageCache/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "building_config": {
      "cluster": "value",
      "image_pull_secrets": [
        {}
      ]
    },
    "image_cache_size": 1,
    "images": [
      {}
    ],
    "name": "value",
    "retention_days": 1
  }
}
```

```bash
hcloud CCE CreateImageCache/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "image_cache": {
    "building_config": {
      "cluster": "8b3b4b2d-e39d-11ef-a9ac-0255ac100113",
      "image_pull_secrets": [
        "default:default-secret",
        "test:my-secret"
      ]
    },
    "created_at": "2024-11-25 06:32:34.923248 +0000 UTC",
    "id": "c271e39e-1a6e-4d3d-8fa8-2a36329c68d2",
    "image_cache_size": 25,
    "images": [
      "swr.region.com/test/nginx:v1",
      "busybox:latest"
    ],
    "name": "test-imagecache1",
    "retention_days": 7,
    "status": "Creating"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
