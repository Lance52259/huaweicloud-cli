# ShowRepoTag

Query the image with a specified tag in an image repository.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/tags/{{tag}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --tag
    required    string    path    Image tag name
```

## Examples

```bash
hcloud SWR ShowRepoTag --cli-profile=profileName --namespace=value --repository=value --tag=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Tag ID
  repo_id
    integer    Repository ID
  tag
    string    Image tag name
  image_id
    string    Image ID
  manifest
    string    Image manifest
  digest
    string    Hash value of an image
  schema
    integer    Docker protocol version, which can be **1** or **2**.
  path
    string    External image pull address, for example, **swr.cn-north-1.myhuaweicloud.com/namespace/repository:tag**.
  internal_path
    string    Internal image pull address. For example, **10.125.0.198:20202/namespace/repository:tag**.
  size
    integer    Image size, ranging from 0 to 9,223,372,036,854,775,807.
  is_trusted
    boolean    The default value is **false**.
  created
    string    Time when an image is created. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  updated
    string    Time when an image is updated. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  domain_id
    string    Account ID
  tag_type
    integer    **0**: manifest; **1**: manifest list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created": "2018-07-06T06:18:55Z",
  "digest": "sha256:57b605845a6367c34bfb6ea6477f16852f59aa1861a2b51d10ab77ae0a1dc9c3",
  "domain_id": "0503dda878000fed0f75c0096d70a960",
  "id": 0,
  "image_id": "741f24a795d6d93d7c6edd11780d63c13e16c39615dd9d223378a57a836f2ee6",
  "internal_path": "10.125.0.198:20202/namespace/busybox:latest",
  "is_trusted": false,
  "manifest": "{\"schemaVersion\":2,\"mediaType\":\"application/vnd.docker.distribution.manifest.v2+json\",\"config\":{\"mediaType\":\"application/vnd.docker.container.image.v1+json\",\"size\":1862,\"digest\":\"sha256:741f24a795d6d93d7c6edd11780d63c13e16c39615dd9d223378a57a836f2ee6\"},\"layers\":[{\"mediaType\":\"application/vnd.docker.image.rootfs.diff.tar.gzip\",\"size\":1292800,\"digest\":\"sha256:8ac8bfaff55af948c796026ee867448c5b5b5d9dd3549f4006d9759b25d4a893\"},{\"mediaType\":\"application/vnd.docker.image.rootfs.diff.tar.gzip\",\"size\":10240,\"digest\":\"sha256:77ddbf3a9fe11e81761a0f9df43a28e3e6f29bbb53c0c8cf71cd7efa69729aed\"}]}",
  "path": "swr.cn-north-1.myhuaweicloud.com/namespace/busybox:latest",
  "repo_id": 0,
  "schema": 2,
  "size": 1304902,
  "tag": "latest",
  "tag_type": 0,
  "updated": "2018-07-06T06:18:55Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
