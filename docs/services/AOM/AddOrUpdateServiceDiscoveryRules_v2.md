# AddOrUpdateServiceDiscoveryRules

该接口用于添加或修改一条或多条服务发现规则。同一projectid下可添加的规则上限为100条。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/inv/servicediscoveryrules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --appRules.[N].createTime
    optional    string    body    规则创建时间(创建时不传，修改时传查询返回的createTime)。
  --appRules.[N].desc
    optional    string    body    自定义描述信息
  --appRules.[N].enable
    optional    boolean    body    true、false 规则是否启用。
  --appRules.[N].eventName
    optional    string    body    aom_inventory_rules_event规则事件名称，对于服务发现固定为"aom_inventory_rules_event"。
  --appRules.[N].hostid.[N]
    optional    array<string>    body    主机ID（暂不使用，传空即可）。
  --appRules.[N].id
    optional    string    body    创建时填空，修改时填规则ID。
  --appRules.[N].name
    optional    string    body    规则名称。
    字符长度为4到63位，以小写字母a-z开头，只能包含0-9/a-z/-，不能以-结尾。
  --appRules.[N].projectid
    optional    string    body    租户从IAM申请到的projectid，一般为32位字符串。
  --appRules.[N].spec.aom_metric_relabel_configs
    optional    object    body    指标配置
  --appRules.[N].spec.appType
    optional    string    body    服务类型，用于标记服务的分类，仅用于规则分类和界面展示。可以填写任意字段,如按技术栈分类可填写Java，Python。按作用分类可填写collector(采集)，database(数据库)等。
  --appRules.[N].spec.attrList.[N]
    optional    array<string>    body    属性列表(暂不使用,可不传)。
    cmdLine、env
  --appRules.[N].spec.dataSource
    optional    string    body    数据源
  --appRules.[N].spec.detectLog
    optional    string    body    是否开启日志采集。
    true、false
  --appRules.[N].spec.discoveryRule.[N].checkContent.[N]
    optional    array<string>    body    匹配值。
  --appRules.[N].spec.discoveryRule.[N].checkMode
    optional    string    body    匹配条件。contain、equals
  --appRules.[N].spec.discoveryRule.[N].checkType
    optional    string    body    匹配类型。cmdLine、env、scope
  --appRules.[N].spec.editable
    optional    string    body    是否支持编辑 true、false
  --appRules.[N].spec.isDefaultRule
    optional    string    body    是否为默认规则。
    true、false
  --appRules.[N].spec.isDetect
    optional    string    body    是否为规则预探测场景（预探测场景不会保存规则,仅用于规则下发之前验证该规则能否有效发现节点上的进程）。true、false
  --appRules.[N].spec.logFileFix.[N]
    optional    array<string>    body    日志文件的后缀。
    log、trace、out
  --appRules.[N].spec.logPathRule.[N].args.[N]
    optional    array<string>    body    命令行。
  --appRules.[N].spec.logPathRule.[N].nameType
    optional    string    body    取值类型。
    cmdLineHash
  --appRules.[N].spec.logPathRule.[N].value.[N]
    optional    array<string>    body    日志路径。
  --appRules.[N].spec.nameRule.appNameRule.[N].args.[N]
    optional    array<string>    body    输入值。
  --appRules.[N].spec.nameRule.appNameRule.[N].nameType
    optional    string    body    取值类型。从cmdLineHash、cmdLine、env、str里面选取。
  --appRules.[N].spec.nameRule.appNameRule.[N].value.[N]
    optional    array<string>    body    服务名(仅nameType为cmdLineHash时填写)。
  --appRules.[N].spec.nameRule.applicationNameRule.[N].args.[N]
    optional    array<string>    body    输入值。
  --appRules.[N].spec.nameRule.applicationNameRule.[N].nameType
    optional    string    body    取值类型。
    从cmdLineHash、cmdLine、env、str里面选取。
  --appRules.[N].spec.nameRule.applicationNameRule.[N].value.[N]
    optional    array<string>    body    服务名(仅nameType为cmdLineHash时填写)。
  --appRules.[N].spec.priority
    optional    integer    body    规则优先级。1~9999的整数字符串，默认取值为9999
```

## 请求示例

1. 执行 `hcloud AOM AddOrUpdateServiceDiscoveryRules/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM AddOrUpdateServiceDiscoveryRules/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "appRules": [
      {
        "createTime": "value",
        "desc": "value",
        "enable": true,
        "eventName": "value",
        "hostid": [
          {}
        ],
        "id": "value",
        "name": "value",
        "projectid": "value",
        "spec": {
          "aom_metric_relabel_configs": "value",
          "appType": "value",
          "attrList": [
            {}
          ],
          "dataSource": "value",
          "detectLog": "value",
          "discoveryRule": [
            {
              "checkContent": [
                {}
              ],
              "checkMode": "value",
              "checkType": "value"
            }
          ],
          "editable": "value",
          "isDefaultRule": "value",
          "isDetect": "value",
          "logFileFix": [
            {}
          ],
          "logPathRule": [
            {
              "args": [
                {}
              ],
              "nameType": "value",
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
                "nameType": "value",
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
                "nameType": "value",
                "value": [
                  {}
                ]
              }
            ]
          },
          "priority": 1
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM AddOrUpdateServiceDiscoveryRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorCode
    string    响应码。
  errorMessage
    string    响应信息描述。
  responseStatus
    integer    响应状态码（不再使用）。
  id.[N]
    array<string>    服务发现规则id列表，多AZ配置同步时使用。
  results.[N].{*}
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "SVCSTG.INV.4000115",
  "errorMessage": "apprule name has existed",
  "id": [],
  "results": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
