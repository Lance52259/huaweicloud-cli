# ListPersonalRecentPushEvents

This API is used to query the latest N commit activities.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/user/recent-push-events`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    optional    string    query    **Definition**
    You can call the API used to [[query project list](https://support.huaweicloud.com/en-us/api-projectman/ListProjectsV4.html)](tag:hws)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[query project list](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the unique 32-character UUID of the project.
    **Range**
    A string that can contain 32 characters.
  --size
    optional    integer    query    **Definition**:
    Obtained quantity
```

## Examples

```bash
hcloud CodeArtsRepo ListPersonalRecentPushEvents/v4 --cli-profile=profileName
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
    "author": {
      "id": 9124,
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "created_at": "2025-08-21T16:26:40+08:00",
    "push_data": {
      "action": "created",
      "commit_count": 1,
      "commit_from": null,
      "commit_title": "Initial commit",
      "commit_to": "a05a676d75dd58499f2b2e2d2c9f72aa4ba5d715",
      "ref": "master",
      "ref_type": "branch"
    },
    "repository": {
      "archived": false,
      "created_at": "2025-08-21T16:26:35+08:00",
      "description": "",
      "develop_mode": "CR",
      "http_url_to_repo": "https:/test.com/75f271c4b55545ba9c65ab37206eb968/123111.git",
      "id": 2112044670,
      "moderation_result": true,
      "name": "123111",
      "name_with_namespace": "75f271c4b55545ba9c65ab37206eb968 / group1 / 123111",
      "path": "123111",
      "path_with_namespace": "75f271c4b55545ba9c65ab37206eb968/123111",
      "project_id": "75f271c4b55545ba9c65ab37206eb968",
      "project_name": "test",
      "ssh_url_to_repo": "git@test.com:75f271c4b55545ba9c65ab37206eb968/123111.git",
      "updated_at": "2025-08-21T16:26:35+08:00"
    }
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
