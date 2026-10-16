# ListRepositoryTag

Querying Details About an Image Tag List

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v3/manage/namespaces/{{namespace}}/repos/{{repository}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --limit
    optional    integer    query    Number of returned records,default value 100,max value 1000.
  --marker
    optional    string    query    Specifies the start index for pagination query.
  --order_column
    optional    string    query    Sorted by column. The value can be updated_at (sorted by update time) or tag (sorted by tag). Note: The order_column and order_type parameters must be used together.
  --order_type
    optional    string    query    Sorting type. The value can be desc (descending order) or asc (ascending order). Note: The order_column and order_type parameters must be used together.
  --tag
    optional    string    query    Image tag name
  --with_manifest
    optional    boolean    query    Whether to return the manifest information of the image.
```

## Examples

1. Run `hcloud SWR ListRepositoryTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListRepositoryTag --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "namespace": "value",
    "repository": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "order_column": "value",
    "order_type": "value",
    "tag": "value",
    "with_manifest": true
  }
}
```

```bash
hcloud SWR ListRepositoryTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].id
    integer    Tag ID
  tags.[N].repo_id
    integer    Repository ID
  tags.[N].tag
    string    Image tag name
  tags.[N].image_id
    string    Image ID
  tags.[N].manifest
    string    Image manifest
  tags.[N].digest
    string    Hash value of an image
  tags.[N].schema
    integer    Docker protocol version, which can be **1** or **2**.
  tags.[N].path
    string    External image pull address, for example, **swr.cn-north-1.myhuaweicloud.com/namespace/repository:tag**.
  tags.[N].internal_path
    string    Internal image pull address. For example, **10.125.0.198:20202/namespace/repository:tag**.
  tags.[N].size
    integer    Image size, ranging from 0 to 9,223,372,036,854,775,807.
  tags.[N].is_trusted
    boolean    The default value is **false**.
  tags.[N].created
    string    Time when an image is created. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  tags.[N].updated
    string    Time when an image is updated. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  tags.[N].domain_id
    string    Account ID
  tags.[N].tag_type
    integer    **0**: manifest; **1**: manifest list
  nextMarker
    string    Start cursor for the next pagination query.
  has_more
    boolean    Indicates whether there is a next page during pagination query..
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "has_more": true,
  "nextMarker": "9a909b",
  "tags": [
    {
      "created": "2018-07-06T06:18:55Z",
      "digest": "sha256:57b605845a6367c34bfb6ea6477f16852f59aa1861a2b51d10ab77ae0a1dc9c3",
      "domain_id": "050*****************6d70a9600",
      "id": 1,
      "image_id": "741f24a795d6d93d7c6edd11780d63c13e16c39615dd9d223378a57a836f2ee6",
      "internal_path": "10.125.0.198:20202/namespace/busybox:latest",
      "is_trusted": false,
      "manifest": "",
      "path": "swr.cn-north-1.myhuaweicloud.com/namespace/busybox:latest",
      "repo_id": 1,
      "schema": 2,
      "size": 1304902,
      "tag": "latest",
      "tag_type": 0,
      "updated": "2018-07-06T06:18:55Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
