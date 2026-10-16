# ListRepoAccessories

Query the list of image accessories

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/{{tag}}/accessories`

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
  --limit
    optional    integer    query    Number of returned records,default 10,max 100.
  --offset
    optional    integer    query    Start index, default 0.
```

## Examples

1. Run `hcloud SWR ListRepoAccessories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListRepoAccessories --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "namespace": "value",
    "repository": "value",
    "tag": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud SWR ListRepoAccessories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total of accessories
  accessories.[N].id
    integer    Accessory ID
  accessories.[N].domain_id
    string    domain_id of the accessory image
  accessories.[N].namespace_name
    string    Namespace of the accessory image
  accessories.[N].repo_name
    string    Repository of the accessory image
  accessories.[N].sig_tag
    string    Image Tag of the accessory image
  accessories.[N].sig_digest
    string    Hash value of the accessory image
  accessories.[N].target_digest
    string    Hash value of the image associated with the accessory
  accessories.[N].size
    integer    Size of accessory
  accessories.[N].type
    string    Type of accessory
  accessories.[N].created_at
    string    create time
  accessories.[N].updated_at
    string    update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accessories": [
    {
      "created_at": "2025-11-19T07:50:06.718359Z",
      "domain_id": "01234567891011121314151617181920",
      "id": 3,
      "namespace_name": "test-ns",
      "repo_name": "test_repo",
      "sig_digest": "sha256:a2e0c5543d8345cd7d8a59226edaefc6d757951721cdc1253e20a43b60138322",
      "sig_tag": "sha256-3be96609538ed33e2fc19ed8e3c9db2a4ecfe412ca658cb747f7881cb6e79c70.sig",
      "size": 502,
      "target_digest": "sha256:3be96609538ed33e2fc19ed8e3c9db2a4ecfe412ca658cb747f7881cb6e79c70",
      "type": "signature.cosign",
      "updated_at": "2025-11-19T07:50:06.718359Z"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
