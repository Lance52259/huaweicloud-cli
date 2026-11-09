# AddOrUpdateServiceDiscoveryRules

This API is used to add or modify one or more service discovery rules. A maximum of 100 rules can be added to a project.

- Service: AOM (AOM)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/inv/servicediscoveryrules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --appRules.[N].createTime
    optional    string    body    Creation time. When creating a service discovery rule, leave this parameter blank. When modifying a service discovery rule, enter the returned createTime.
  --appRules.[N].desc
    optional    string    body    Custom description
  --appRules.[N].enable
    optional    boolean    body    Whether a rule is enabled. Values: true and false.
  --appRules.[N].eventName
    optional    string    body    aom_inventory_rules_event
    Rule event name. For service discovery, the fixed value is aom_inventory_rules_event.
  --appRules.[N].hostid.[N]
    optional    array<string>    body    Host ID. Currently, this parameter is not used and can be left blank.
  --appRules.[N].id
    optional    string    body    Rule ID. When creating a service discovery rule, leave this parameter blank. When modifying a service discovery rule, enter a rule ID.
  --appRules.[N].name
    optional    string    body    Rule name, which contains a maximum of 64 characters. It must start with a lowercase letter but cannot end with a hyphen (-). Only digits, lowercase letters, and hyphens are allowed.
  --appRules.[N].projectid
    optional    string    body    Project ID obtained from IAM. Generally, a project ID contains 32 characters.
  --appRules.[N].spec.aom_metric_relabel_configs
    optional    object    body    Metric configuration.
  --appRules.[N].spec.appType
    optional    string    body    Service type, which is used only for rule classification and UI display. You can enter any field. For example, enter Java or Python by technology stack, or enter collector or database by function.
  --appRules.[N].spec.attrList.[N]
    optional    array<string>    body    Attribute list. Currently, this parameter is not used and can be left blank. Values: cmdLine and env.
  --appRules.[N].spec.dataSource
    optional    string    body    Data source.
  --appRules.[N].spec.detectLog
    optional    string    body    Whether to enable log collection. Values: true and false.
  --appRules.[N].spec.discoveryRule.[N].checkContent.[N]
    optional    array<string>    body    Matched value.
  --appRules.[N].spec.discoveryRule.[N].checkMode
    optional    string    body    Match condition. Values: contain and equals.
  --appRules.[N].spec.discoveryRule.[N].checkType
    optional    string    body    Match type. Values: cmdLine, env, and scope.
  --appRules.[N].spec.editable
    optional    string    body    Whether to support editing. Options: true and false.
  --appRules.[N].spec.isDefaultRule
    optional    string    body    Whether the rule is the default one. Values: true and false.
  --appRules.[N].spec.isDetect
    optional    string    body    Whether the scenario is a pre-check scenario. No rules will be saved in the pre-check scenario. This scenario is designed only to check whether a rule can detect node processes before it is delivered.
    Values: true and false.
  --appRules.[N].spec.logFileFix.[N]
    optional    array<string>    body    Log file suffix. Values: log, trace, and out.
  --appRules.[N].spec.logPathRule.[N].args.[N]
    optional    array<string>    body    Command.
  --appRules.[N].spec.logPathRule.[N].nameType
    optional    string    body    Value type, which can be cmdLineHash.
  --appRules.[N].spec.logPathRule.[N].value.[N]
    optional    array<string>    body    Log path.
  --appRules.[N].spec.nameRule.appNameRule.[N].args.[N]
    optional    array<string>    body    Input value.
  --appRules.[N].spec.nameRule.appNameRule.[N].nameType
    optional    string    body    Value type. Values: cmdLineHash, cmdLine, env, and str.
  --appRules.[N].spec.nameRule.appNameRule.[N].value.[N]
    optional    array<string>    body    Service name, which is mandatory only when the value of nameType is cmdLineHash.
  --appRules.[N].spec.nameRule.applicationNameRule.[N].args.[N]
    optional    array<string>    body    Input value.
  --appRules.[N].spec.nameRule.applicationNameRule.[N].nameType
    optional    string    body    Value type. Values: cmdLineHash, cmdLine, env, and str.
  --appRules.[N].spec.nameRule.applicationNameRule.[N].value.[N]
    optional    array<string>    body    Service name, which is mandatory only when the value of nameType is cmdLineHash.
  --appRules.[N].spec.priority
    optional    integer    body    Rule priority. Value range: 1 to 9999. Default value: 9999.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM AddOrUpdateServiceDiscoveryRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM AddOrUpdateServiceDiscoveryRules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "appRules": [
      {
        "createTime": "string",
        "desc": "string",
        "enable": "true",
        "eventName": "aom_inventory_rules_event",
        "hostid": [
          {}
        ],
        "id": "302367e04c0b",
        "name": "icagent",
        "projectid": "be891bffc1cf",
        "spec": {
          "aom_metric_relabel_configs": {},
          "appType": "\"\"",
          "attrList": [
            {}
          ],
          "dataSource": "string",
          "detectLog": "true",
          "discoveryRule": [
            {
              "checkContent": [
                {}
              ],
              "checkMode": "contain",
              "checkType": "cmdLine"
            }
          ],
          "editable": "true",
          "isDefaultRule": "true",
          "isDetect": true,
          "logFileFix": [
            {}
          ],
          "logPathRule": [
            {
              "args": [
                {}
              ],
              "nameType": "\"\"",
              "value": [
                {}
              ]
            }
          ],
          "nameRule": {
            "appNameRule": [
              {
                "args": [
                  {}
                ],
                "nameType": "cmdLineHash",
                "value": [
                  {}
                ]
              }
            ],
            "applicationNameRule": [
              {
                "args": [
                  {}
                ],
                "nameType": "cmdLineHash",
                "value": [
                  {}
                ]
              }
            ]
          },
          "priority": 9999
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM AddOrUpdateServiceDiscoveryRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  errorCode
    string    Response code.
  errorMessage
    string    Response message.
  responseStatus
    integer    Response status code (no longer used).
  id.[N]
    array<string>    Service discovery rule ID list. This parameter is used during cross-AZ configuration synchronization.
  results.[N].{*}
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorCode": "SVCSTG.INV.2000000",
  "errorMessage": null,
  "id": [],
  "results": [
    {
      "id": "b53a5152-****-****-****-302367e04c0b",
      "name": "aom_inventory_rules_event"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errorCode": "SVCSTG.INV.4000115",
  "errorMessage": "apprule name has existed",
  "id": [],
  "results": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
