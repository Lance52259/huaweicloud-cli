# ListServiceDiscoveryRules

该接口用于查询系统当前已存在的服务发现规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/inv/servicediscoveryrules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    具体的服务发现规则ID，可以精确匹配到一条服务发现规则。不传时返回project下所有服务发现规则的列表。
```

## 请求示例

```bash
hcloud AOM ListServiceDiscoveryRules/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  appRules.[N].createTime
    string    规则创建时间(创建时不传，修改时传查询返回的createTime)。
  appRules.[N].enable
    boolean    true、false 规则是否启用。
  appRules.[N].eventName
    string    aom_inventory_rules_event规则事件名称，对于服务发现固定为"aom_inventory_rules_event"。
  appRules.[N].hostid.[N]
    array<string>    主机ID（暂不使用，传空即可）。
  appRules.[N].id
    string    创建时填空，修改时填规则ID。
  appRules.[N].name
    string    规则名称。
    字符长度为4到63位，以小写字母a-z开头，只能包含0-9/a-z/-，不能以-结尾。
  appRules.[N].projectid
    string    租户从IAM申请到的projectid，一般为32位字符串。
  appRules.[N].spec.appType
    string    服务类型，用于标记服务的分类，仅用于规则分类和界面展示。可以填写任意字段,如按技术栈分类可填写Java，Python。按作用分类可填写collector(采集)，database(数据库)等。
  appRules.[N].spec.attrList.[N]
    array<string>    属性列表(暂不使用,可不传)。
    cmdLine、env
  appRules.[N].spec.detectLog
    string    是否开启日志采集。
    true、false
  appRules.[N].spec.discoveryRule.[N].checkContent.[N]
    array<string>    匹配值。
  appRules.[N].spec.discoveryRule.[N].checkMode
    string    匹配条件。contain、equals
  appRules.[N].spec.discoveryRule.[N].checkType
    string    匹配类型。cmdLine、env、scope
  appRules.[N].spec.isDefaultRule
    string    是否为默认规则。
    true、false
  appRules.[N].spec.isDetect
    string    是否为规则预探测场景（预探测场景不会保存规则,仅用于规则下发之前验证该规则能否有效发现节点上的进程）。true、false
  appRules.[N].spec.logFileFix.[N]
    array<string>    日志文件的后缀。
    log、trace、out
  appRules.[N].spec.logPathRule.[N].args.[N]
    array<string>    命令行。
  appRules.[N].spec.logPathRule.[N].nameType
    string    取值类型。
    cmdLineHash
  appRules.[N].spec.logPathRule.[N].value.[N]
    array<string>    日志路径。
  appRules.[N].spec.nameRule.appNameRule.[N].nameType
    string    取值类型。从cmdLineHash、cmdLine、env、str里面选取。
  appRules.[N].spec.nameRule.appNameRule.[N].args.[N]
    array<string>    输入值。
  appRules.[N].spec.nameRule.appNameRule.[N].value.[N]
    array<string>    服务名(仅nameType为cmdLineHash时填写)。
  appRules.[N].spec.nameRule.applicationNameRule.[N].nameType
    string    取值类型。
    从cmdLineHash、cmdLine、env、str里面选取。
  appRules.[N].spec.nameRule.applicationNameRule.[N].args.[N]
    array<string>    输入值。
  appRules.[N].spec.nameRule.applicationNameRule.[N].value.[N]
    array<string>    服务名(仅nameType为cmdLineHash时填写)。
  appRules.[N].spec.priority
    integer    规则优先级。1~9999的整数字符串，默认取值为9999
  appRules.[N].spec.dataSource
    string    数据源
  appRules.[N].spec.editable
    string    是否支持编辑 true、false
  appRules.[N].spec.aom_metric_relabel_configs
    object    指标配置
  appRules.[N].desc
    string    自定义描述信息
  errorCode
    string    响应码,AOM_INVENTORY_2000000代表正常返回。
  errorMessage
    string    响应信息描述。
  id.[N]
    array<string>    服务发现规则id列表，多AZ配置同步时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "appRules": [
    {
      "createTime": "1694705814424",
      "desc": "自定义描述/User-defined description",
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
### 错误响应示例（HTTP 404）

```json
{
  "appRules": [],
  "errorCode": "SVCSTG.INV.4040000",
  "errorMessage": "Inventory does not exists",
  "id": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
