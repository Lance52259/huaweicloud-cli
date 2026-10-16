# ListScenes2

This API is used to query the information about the application analysis capability in a scene, including information about the applications, parameters, and function details.

- Service: GES (GES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/graphs/scenes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_name
    optional    string    query    Application name. If only scene_name and application_name are specified, details about the applications requested by application_name will be returned. If scene_name, application_name, and graph_id are left empty, details of all scene applications will be returned.
  --graph_id
    optional    string    query    Graph ID. If only graph_id is set, details about all the subscribed applications of the graph ID will be returned. If scene_name, application_name, and graph_id are left empty, details of all scene applications will be returned.
  --scene_name
    optional    string    query    Scene name. If only scene_name is specified, all application details in the specified scene will be returned. If only scene_name and application_name are specified, details about the applications requested by application_name will be returned. If scene_name, application_name, and graph_id are left empty, details of all scene applications will be returned.
```

## Examples

```bash
hcloud GES ListScenes2/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].scene
    string    Scene name
  results.[N].name
    string    Application name
  results.[N].params.[N].name
    string    Parameter name
  results.[N].params.[N].type
    string    Parameter type. The value range is ["string","int"]. Currently, only "string" is supported.
  results.[N].params.[N].default_value
    string    The value can be left empty or a specified value. If you left the value empty, the parameter is not nullable.
  results.[N].description
    string    Description of an application in a scene
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "description": "(user)-[friends]-\u003e(user),(user)-[rates]-\u003e(movie)",
      "name": "movie_recommendation",
      "params": [
        {
          "default_value": "",
          "name": "user",
          "type": "string"
        }
      ],
      "scene": "MovieSocialNetwork_V2"
    },
    {
      "description": "(user)-[friends]-\u003e(user)，(user)-[rates]-\u003e(movie)",
      "name": "friend_recommendation",
      "params": [
        {
          "default_value": "",
          "name": "user",
          "type": "string"
        }
      ],
      "scene": "MovieSocialNetwork_V2"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7016",
  "error_msg": "The request body or header is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
