# ListRepositoryTags

Query the list of image tags.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --filter
    optional    string    query    Enter offset::{offset}|limit::{limit}|order_column::{order_column}|order_type::{order_type}|tag::{tag}. {limit} indicates the number of returned records. {offset} indicates the start index.
    {order_column} indicates sorting by column and can be set to updated_at (sorting by update time). {order_type} indicates the sorting type and can be set to desc (sorting in descending order) or asc (sorting in ascending order). {tag} indicates the image version.
  --limit
    optional    string    query    Number of returned records,default 100,max 1000. Parameters **offset** and **limit** should always be used together.
  --offset
    optional    string    query    Start index. Parameters **offset** and **limit** should always be used together.
  --order_column
    optional    string    query    Sorting by column. You can set this parameter to **updated_at** (sorting by update time).
  --order_type
    optional    string    query    Sorting type. You can set this parameter to **desc** (descending sort) or **asc** (ascending sort).
  --tag
    optional    string    query    Image tag name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListRepositoryTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListRepositoryTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "namespace": "value",
    "repository": "value"
  },
  "query": {
    "filter": "value",
    "limit": "value",
    "offset": "value",
    "order_column": "value",
    "order_type": "value",
    "tag": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListRepositoryTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    Tag ID
  [N].repo_id
    integer    Repository ID
  [N].Tag
    string    Image tag name
  [N].image_id
    string    Image ID
  [N].manifest
    string    Image manifest
  [N].digest
    string    Hash value of an image
  [N].schema
    integer    Docker protocol version, which can be **1** or **2**.
  [N].path
    string    External image pull address, for example, **swr.cn-north-1.myhuaweicloud.com/namespace/repository:tag**.
  [N].internal_path
    string    Internal image pull address. For example, **10.125.0.198:20202/namespace/repository:tag**.
  [N].size
    integer    Image size, ranging from 0 to 9,223,372,036,854,775,807.
  [N].is_trusted
    boolean    The default value is **false**.
  [N].created
    string    Time when an image is created. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  [N].updated
    string    Time when an image is updated. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  [N].deleted
    string    Time when an image is deleted. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  [N].domain_id
    string    Account ID
  [N].scanned
    boolean    Whether the image has been scanned
  [N].tag_type
    integer    **0**: manifest; **1**: manifest list
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "Tag": "latest",
    "created": "2018-07-06T06:18:55Z",
    "deleted": null,
    "digest": "sha256:57b605845a6367c34bfb6ea6477f16852f59aa1861a2b51d10ab77ae0a1dc9c3",
    "domain_id": "0503dda878000fed0f75c0096d70a960",
    "id": 0,
    "image_id": "741f24a795d6d93d7c6edd11780d63c13e16c39615dd9d223378a57a836f2ee6",
    "internal_path": "10.125.0.198:20202/namespace/busybox:latest",
    "is_trusted": false,
    "manifest": "{\"schemaVersion\":2,\"mediaType\":\"application/vnd.docker.distribution.manifest.v2+json\",\"config\":{\"mediaType\":\"application/vnd.docker.container.image.v1+json\",\"size\":1862,\"digest\":\"sha256:741f24a795d6d93d7c6edd11780d63c13e16c39615dd9d223378a57a836f2ee6\"},\"layers\":[{\"mediaType\":\"application/vnd.docker.image.rootfs.diff.tar.gzip\",\"size\":1292800,\"digest\":\"sha256:8ac8bfaff55af948c796026ee867448c5b5b5d9dd3549f4006d9759b25d4a893\"},{\"mediaType\":\"application/vnd.docker.image.rootfs.diff.tar.gzip\",\"size\":10240,\"digest\":\"sha256:77ddbf3a9fe11e81761a0f9df43a28e3e6f29bbb53c0c8cf71cd7efa69729aed\"}]}",
    "path": "swr.cn-north-1.myhuaweicloud.com/namespace/busybox:latest",
    "repo_id": 0,
    "scanned": false,
    "schema": 2,
    "size": 1304902,
    "tag_type": 0,
    "updated": "2018-07-06T06:18:55Z"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
