# ListServiceDiscoveryRules

This API is used to query existing service discovery rules in the system.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v1/{{project_id}}/inv/servicediscoveryrules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    Service discovery rule ID, which corresponds to a service discovery rule. If this parameter is left blank, all service discovery rules in the project are returned.
```

## Examples

```bash
hcloud AOM ListServiceDiscoveryRules/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  appRules.[N].createTime
    string    Creation time. When creating a service discovery rule, leave this parameter blank. When modifying a service discovery rule, enter the returned createTime.
  appRules.[N].enable
    boolean    Whether a rule is enabled. Values: true and false.
  appRules.[N].eventName
    string    aom_inventory_rules_event
    Rule event name. For service discovery, the fixed value is aom_inventory_rules_event.
  appRules.[N].hostid.[N]
    array<string>    Host ID. Currently, this parameter is not used and can be left blank.
  appRules.[N].id
    string    Rule ID. When creating a service discovery rule, leave this parameter blank. When modifying a service discovery rule, enter a rule ID.
  appRules.[N].name
    string    Rule name, which contains a maximum of 64 characters. It must start with a lowercase letter but cannot end with a hyphen (-). Only digits, lowercase letters, and hyphens are allowed.
  appRules.[N].projectid
    string    Project ID obtained from IAM. Generally, a project ID contains 32 characters.
  appRules.[N].spec.appType
    string    Service type, which is used only for rule classification and UI display. You can enter any field. For example, enter Java or Python by technology stack, or enter collector or database by function.
  appRules.[N].spec.attrList.[N]
    array<string>    Attribute list. Currently, this parameter is not used and can be left blank. Values: cmdLine and env.
  appRules.[N].spec.detectLog
    string    Whether to enable log collection. Values: true and false.
  appRules.[N].spec.discoveryRule.[N].checkContent.[N]
    array<string>    Matched value.
  appRules.[N].spec.discoveryRule.[N].checkMode
    string    Match condition. Values: contain and equals.
  appRules.[N].spec.discoveryRule.[N].checkType
    string    Match type. Values: cmdLine, env, and scope.
  appRules.[N].spec.isDefaultRule
    string    Whether the rule is the default one. Values: true and false.
  appRules.[N].spec.isDetect
    string    Whether the scenario is a pre-check scenario. No rules will be saved in the pre-check scenario. This scenario is designed only to check whether a rule can detect node processes before it is delivered.
    Values: true and false.
  appRules.[N].spec.logFileFix.[N]
    array<string>    Log file suffix. Values: log, trace, and out.
  appRules.[N].spec.logPathRule.[N].args.[N]
    array<string>    Command.
  appRules.[N].spec.logPathRule.[N].nameType
    string    Value type, which can be cmdLineHash.
  appRules.[N].spec.logPathRule.[N].value.[N]
    array<string>    Log path.
  appRules.[N].spec.nameRule.appNameRule.[N].nameType
    string    Value type. Values: cmdLineHash, cmdLine, env, and str.
  appRules.[N].spec.nameRule.appNameRule.[N].args.[N]
    array<string>    Input value.
  appRules.[N].spec.nameRule.appNameRule.[N].value.[N]
    array<string>    Service name, which is mandatory only when the value of nameType is cmdLineHash.
  appRules.[N].spec.nameRule.applicationNameRule.[N].nameType
    string    Value type. Values: cmdLineHash, cmdLine, env, and str.
  appRules.[N].spec.nameRule.applicationNameRule.[N].args.[N]
    array<string>    Input value.
  appRules.[N].spec.nameRule.applicationNameRule.[N].value.[N]
    array<string>    Service name, which is mandatory only when the value of nameType is cmdLineHash.
  appRules.[N].spec.priority
    integer    Rule priority. Value range: 1 to 9999. Default value: 9999.
  appRules.[N].spec.dataSource
    string    Data source.
  appRules.[N].spec.editable
    string    Whether to support editing. Options: true and false.
  appRules.[N].spec.aom_metric_relabel_configs
    object    Metric configuration.
  appRules.[N].desc
    string    Custom description
  errorCode
    string    Response code. AOM_INVENTORY_2000000: Success response.
  errorMessage
    string    Response message.
  id.[N]
    array<string>    Service discovery rule ID list. This parameter is used during cross-AZ configuration synchronization.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "appRules": [
    {
      "createTime": "1694705814424",
      "desc": "Custom description",
      "enable": true,
      "eventName": "aom_inventory_rules_event",
      "hostid": [],
      "id": "********-6066-****-8cc7-********",
      "name": "icaaant",
      "projectid": "684fc87a79d7xxxx22e62a7da95b",
      "spec": {
        "aom_metric_relabel_configs": null,
        "appType": "",
        "attrList": [
          "cmdLine"
        ],
        "dataSource": null,
        "detectLog": "true",
        "discoveryRule": [
          {
            "checkContent": [
              "-DNFW=ica**nt"
            ],
            "checkMode": "contain",
            "checkType": "cmdLine"
          }
        ],
        "editable": null,
        "isDefaultRule": null,
        "isDetect": "false",
        "logFileFix": [
          "log",
          "trace",
          "out"
        ],
        "logPathRule": [],
        "nameRule": {
          "appNameRule": [
            {
              "args": [
                "/opt/********* -DNFW=ica**nt"
              ],
              "nameType": "cmdLineHash",
              "value": [
                "aicagentserver"
              ]
            }
          ],
          "applicationNameRule": [
            {
              "args": [
                "/opt/*********** -DNFW=ica**nt"
              ],
              "nameType": "cmdLineHash",
              "value": [
                "aica**nt"
              ]
            }
          ]
        },
        "priority": 9999
      }
    }
  ],
  "errorCode": "SVCSTG.INV.2000000",
  "errorMessage": null,
  "id": []
}
```
### Error response example (HTTP 404)

```json
{
  "appRules": [],
  "errorCode": "SVCSTG.INV.4040000",
  "errorMessage": "Inventory does not exists",
  "id": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
