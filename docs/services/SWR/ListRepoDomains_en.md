# ListRepoDomains

Obtain the list of shared accounts.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repositories/{{repository}}/access-domains`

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
hcloud SWR ListRepoDomains --cli-profile=profileName --namespace=value --repository=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].namespace
    string    Namespace
  [N].repository
    string    Image repository
  [N].access_domain
    string    Shared tenant name
  [N].permit
    string    Permissions
  [N].deadline
    string    Deadline
  [N].description
    string    Description
  [N].creator_id
    string    Creator ID
  [N].creator_name
    string    Creator username
  [N].created
    string    Time when an image is created. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  [N].updated
    string    Time when an image is updated. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  [N].status
    boolean    Status. **true**: valid **false: expired.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "access_domain": "swr",
    "created": "2017-04-08T14:12:23Z",
    "creator_id": "fb3f175c1fd146ab8cdae3272be6107b",
    "creator_name": "huawei",
    "deadline": "2018-10-01T16:00:00.000Z",
    "description": "description",
    "namespace": "huawei",
    "permit": "read",
    "repository": "paas",
    "status": "\u0001false\n",
    "updated": "2017-04-13T21:01:11Z"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
