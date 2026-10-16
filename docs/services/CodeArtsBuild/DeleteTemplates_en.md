# DeleteTemplates

Deleting a Build Template

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `DELETE /v3/templates/{{uuid}}/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --uuid
    required    string    path    uuid
```

## Examples

```bash
hcloud CodeArtsBuild DeleteTemplates --cli-profile=profileName --uuid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].favourite
    boolean    Indicates whether to add a template to favorites.
  result.[N].id
    string    ID in the database.
  result.[N].uuid
    string    uuid
  result.[N].template.steps.[N].properties.{*}
    object    Specific Construction Procedure
  result.[N].template.steps.[N].module_id
    string    Indicates the ID of the building module.
  result.[N].template.steps.[N].name
    string    Building Module Name
  result.[N].template.steps.[N].version
    string    Build version
  result.[N].template.steps.[N].enable
    boolean    Whether to enable this feature.
  result.[N].type
    string    Template category.
  result.[N].public
    boolean    Whether the Template Is Public
  result.[N].name
    string    Template Naming
  result.[N].create_time
    string    Created
  result.[N].domain_id
    string    domainId
  result.[N].weight
    number    Weight
  result.[N].user_id
    string    User ID.
  result.[N].user_name
    string    User Name
  result.[N].domain_name
    string    Domain Name
  result.[N].scope
    string    Template scope. The default value is custom for a user-defined template.
  result.[N].description
    string    Template Description
  result.[N].tool_type
    string    Build tool type, which can be YAML build or action build.
  result.[N].intl_description
    object    intl Description
  result.[N].parameters.[N].name
    string    Parameter definition name. The default value is hudson.model.StringParameterDefinition.
  result.[N].parameters.[N].params.[N].name
    string    Parameter Field Name
  result.[N].parameters.[N].params.[N].value
    string    Parameter Field Value
  result.[N].parameters.[N].params.[N].limits.[N].disable
    string    Indicates whether the configuration takes effect. The default value is 0, indicating that the configuration takes effect.
  result.[N].parameters.[N].params.[N].limits.[N].display_name
    string    Name of a parameter.
  result.[N].parameters.[N].params.[N].limits.[N].name
    string    Parameter
  result.[N].i18n
    object    i18n
  error
    string    An error message is returned.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": "error_message",
  "result": [
    {
      "create_time": "2023-11-08T14:27:26.796+00:00",
      "description": "example_description",
      "domain_id": "60056bab32fd450aa265b89428f425e06",
      "domain_name": "example_name",
      "favourite": true,
      "i18n": "i18n",
      "id": "654b9ace9da6c9407793a936",
      "intl_description": "example_description",
      "name": "example_name",
      "parameters": [
        "string"
      ],
      "public": "true",
      "scope": "custom",
      "template": {
        "steps": [
          "{ \"Properties\": {\n    \"image\": \"maven3.5.3-jdk8-open\",\n    \"settingMode\": \"auto\",\n    \"userPublicRepositories\": [],\n    \"userPrivateRepositories\": [],\n    \"pomMode\": \"no\",\n    \"releaseArtifact\": {\n        \"displayName\": \"\",\n        \"value\": \"\"\n    },\n    \"snapshotArtifact\": {\n        \"displayName\": \"\",\n        \"value\": \"\"\n    },\n    \"deal\": \"notDeal\",\n    \"ignoreTest\": false,\n    \"file\": \"**/TEST*.xml\",\n    \"junitCoverageSwitch\": false,\n    \"coverageReportPath\": \"**/site/jacoco\",\n    \"cacheOption\": \"cached\",\n    \"command\": \"Packing\\n#Parameter description: \\n#\\t\\t-Dmaven.test.skip=true: Skip unit tests\\n#\\t\\t-U: Check dependency updates during each build. This prevents the snapshot version dependency in the cache from being updated, but some performance is affected.\\n#\\t\\t-e -X: Print debugging information. You are advised to use this parameter when locating difficult build problems. \\n#\\t\\t-B: Run in batch mode to avoid the ArrayIndexOutOfBoundsException exception during log printing. \\n#Application scenario: Use the \\nmvn package -Dmaven.test.skip=true -U -e -X -B\\n\\n# function when packaging a project and unit tests are not required: packaging; The unit test fails to be executed, but the unit test cases are ignored. Each build check depends on the update. \\n#Application scenario: The unit test needs to be executed and the unit test report service provided by the build is used to collect statistics on the execution status. \\n#Application condition: Select to process the unit test result in Unit Test. Enter the correct path of the test result file. \\n#mvn package -Dmaven.test.failure.ignore=true -U -e -X -B\\n\\n# Function: Pack and release the dependency package to the private dependency library. \\n#Application scenario: Release the build result of the current project to the private dependency library for reference by other Maven projects. \\n#Precautions: The target repository uploaded here is the private dependency repository of CodeArts. Note that the \\n#mvn deploy -Dmaven.test.skip=true -U -e -X -B is different from the software release repository.\",\n    \"doCheck\": \"disable\",\n    \"dependencyProjectDir\": \"./\",\n    \"dependencySettings\": \"~/.m2/settings.xml\",\n    \"dependencyCheckParam\": \" \"\n}, \"module_id\": \"devcloud2018.codeci_action_20043.action\", \"name\": \"Maven\", \"version\": \"20231001.6\", \"enable\": true },\n"
        ]
      },
      "tool_type": "yaml",
      "type": "codeci",
      "user_id": "ae22fd035f354cfa8d82d3f1cdad0446",
      "user_name": "devcloud_123",
      "uuid": "96f24b5675864a37ba1d2b776d86d000",
      "weight": "0.0"
    }
  ],
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
