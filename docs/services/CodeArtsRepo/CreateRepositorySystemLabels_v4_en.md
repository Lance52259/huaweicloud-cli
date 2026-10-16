# CreateRepositorySystemLabels

This API is used to create a repository system tag.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/system-labels`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo CreateRepositorySystemLabels/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "color": "#CC0033",
    "description": "Fix bug",
    "expires_at": null,
    "id": 196,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Bug",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#f90027",
    "description": "Fix critical defects",
    "expires_at": null,
    "id": 197,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Critical",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#428BCA",
    "description": "New features",
    "expires_at": null,
    "id": 198,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Feature",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#F0AD4E",
    "description": "Fix major defects",
    "expires_at": null,
    "id": 199,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Major",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#0033CC",
    "description": "Fix minor defects",
    "expires_at": null,
    "id": 200,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Minor",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#A8D695",
    "description": "Optimization suggestions",
    "expires_at": null,
    "id": 201,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Suggestion",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#333333"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
