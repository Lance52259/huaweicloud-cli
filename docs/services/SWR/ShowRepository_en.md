# ShowRepository

Query the brief information on an image repository.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
```

## Examples

```bash
hcloud SWR ShowRepository --cli-profile=profileName --namespace=value --repository=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Repository ID
  ns_id
    integer    Namespace ID
  name
    string    Repository name
  category
    string    Repository category (to be changed; one image will have multiple labels)
  description
    string    Repository description
  creator_id
    string    Repository creator ID
  creator_name
    string    Repository creator
  size
    integer    Repository size
  is_public
    boolean    Whether the repository is public. When the value is **true**, it indicates the repository is public. When the value is **false**, it indicates the repository is private.
  num_images
    integer    Number of images in the repository, ranging from 0 to 9,223,372,036,854,775,807
  num_download
    integer    Download times
  url
    string    URL of the repository logo (not in use)
  path
    string    External image pull address, for example, **swr.cn-north-1.myhuaweicloud.com/namespace/repository**.
  internal_path
    string    Internal image pull address, for example, **10.125.0.198:20202/namespace/repository**.
  created
    string    Time when a repository is created. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  updated
    string    Time when a repository is updated. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  domain_id
    string    Account ID
  priority
    integer    Image sorting priority
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "other",
  "created": "2017-08-17T12:00:03.915153267Z",
  "creator_id": "1",
  "creator_name": "admin",
  "description": "containerops",
  "domain_id": "da44776c316c4a99b3683bb174f8821b",
  "id": 0,
  "internal_path": "10.125.0.198:20202/namespace/repository",
  "is_public": false,
  "name": "busybox",
  "ns_id": 0,
  "num_download": 0,
  "num_images": 0,
  "path": "swr.cn-north-1.myhuaweicloud.com/namespace/repository",
  "priority": 0,
  "size": 2099575,
  "updated": "2017-08-17T12:00:03.915153267Z",
  "url": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
