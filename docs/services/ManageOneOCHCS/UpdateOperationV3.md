# UpdateOperationV3

修改操作接口V3

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/moautoops/v3/operations/{{operationId}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --operationId
    required    string    path    操作id。
  --certsn
    required    string    query    证书的序列号，证书在运维面的系统-系统集成-信任证书处上传，用于建立回调用的HTTPS连接并将noise值加密回调给用户。
  --noise
    required    string    query    加密密文，用于验证回调请求。
  --timestamp
    required    integer    query    发送操作请求时间，毫秒级时间戳。
  --verifyUrl
    required    string    query    用户自行创建的回调服务器地址，用于用户接收回调请求验证脚本内容，需使用HTTPS协议，用脚本内容计算出的SHA256值作为路径参数置于末尾。
  --execEnv
    required    string    body    脚本执行环境。可取值为：
    * remote  （远程主机）
    * local（本地执行）
  --execution.content
    required    string    body    脚本内容。
  --execution.language
    required    string    body    脚本语言。可取值为：
    * python
    * shell
    * bat
  --execution.runner
    required    string    body    执行用户。
  --execution.scriptId
    required    string    body    脚本在用户系统中的源ID，会传给回调服务器用于验证脚本
  --execution.timeoutSeconds
    required    integer    body    执行脚本的超时时间(单位:秒)。
  --name
    required    string    body    操作名称。
  --resourceLimit.policy
    required    string    body    资源限制策略。可取值为：
    * default （系统默认限制）
    * unlimited （不限制）
    * custom （自定义限制）
  --status
    required    string    body    发布状态。可取值为：
    * published （已发布）
    * unpublished （未发布）
  --cloudService
    optional    string    body    云服务标识。
  --cloudServiceVersion
    optional    string    body    云服务版本。
  --description
    optional    string    body    操作描述。
  --inputs.[N].defaultValue
    optional    string    body    默认值。
  --inputs.[N].description
    optional    string    body    参数描述。
  --inputs.[N].descriptionEnUs
    optional    string    body    国际化参数描述。
  --inputs.[N].encrypted
    optional    boolean    body    是否加密
  --inputs.[N].id
    optional    integer    body    输入参数id(仅用于查询，创建/修改操作时不需要传该字段)。
  --inputs.[N].name
    optional    string    body    参数名称。
  --inputs.[N].nameTip
    optional    string    body    参数名称提示。
  --inputs.[N].nameTipEnUs
    optional    string    body    国际化参数名称提示。
  --inputs.[N].paramExtValues.[N].{*}
    optional    string    body    参数扩展信息，文件类型参数包含文件名、id、服务器id，枚举类型参数包含id、枚举名、枚举英文名、枚举id(仅用于查询，创建/修改操作时不需要传该字段)。
  --inputs.[N].paramSeq
    optional    integer    body    参数顺序ID(仅用于查询，创建/修改操作时不需要传该字段)。
  --inputs.[N].paramType
    optional    string    body    参数类型。可取值为：
    * text（文本）
    * date（日期参数）
    * enum (枚举参数，仅支持查询，不支持创建/修改）
    * file（文件参数，仅支持查询，不支持创建/修改）
  --inputs.[N].required
    optional    boolean    body    是否必须
  --inputs.[N].validateRule
    optional    string    body    校验规则(仅适用于文本参数)。
  --outputs.[N].description
    optional    string    body    参数描述。
  --outputs.[N].descriptionEnUs
    optional    string    body    国际化参数描述。
  --outputs.[N].encrypted
    optional    boolean    body    是否加密。
  --outputs.[N].id
    optional    integer    body    操作输出参数id。
  --outputs.[N].name
    optional    string    body    参数名称。
  --outputs.[N].paramType
    optional    string    body    参数类型。可取值为：
    * text  （文本）
    * file（文件）
    * date（日期参数）
  --packageName
    optional    string    body    包名称。
  --packageVersion
    optional    string    body    包版本。
  --resourceLimit.limits.[N].limitResourceType
    optional    string    body    资源类型。可取值为：
    * cpu （CPU）
    * memory （内存）
    * subProcess （子进程）
    * stackSize （栈大小）
    * fileHandler （文件句柄数）
    * diskReadRate （磁盘读速率）
    * diskWriteRate （磁盘写速率）
  --resourceLimit.limits.[N].limitType
    optional    string    body    限制方式。可取值为：
    * absolute （绝对限制）
    * unlimited （不限制）
    * relative （相对限制）
  --resourceLimit.limits.[N].value
    optional    string    body    限制值。
  --version
    optional    integer    body    操作版本。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS UpdateOperationV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS UpdateOperationV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloudService": "value",
    "cloudServiceVersion": "value",
    "description": "value",
    "execEnv": "value",
    "execution": {
      "content": "value",
      "language": "value",
      "runner": "value",
      "scriptId": "value",
      "timeoutSeconds": 1
    },
    "inputs": [
      {
        "defaultValue": "value",
        "description": "value",
        "descriptionEnUs": "value",
        "encrypted": true,
        "id": 1,
        "name": "value",
        "nameTip": "value",
        "nameTipEnUs": "value",
        "paramExtValues": [
          {
            "{*}": "value"
          }
        ],
        "paramSeq": 1,
        "paramType": "value",
        "required": true,
        "validateRule": "value"
      }
    ],
    "name": "value",
    "outputs": [
      {
        "description": "value",
        "descriptionEnUs": "value",
        "encrypted": true,
        "id": 1,
        "name": "value",
        "paramType": "value"
      }
    ],
    "packageName": "value",
    "packageVersion": "value",
    "resourceLimit": {
      "limits": [
        {
          "limitResourceType": "value",
          "limitType": "value",
          "value": "value"
        }
      ],
      "policy": "value"
    },
    "status": "value",
    "version": 1
  },
  "path": {
    "operationId": "value"
  },
  "query": {
    "certsn": "value",
    "noise": "value",
    "timestamp": 1,
    "verifyUrl": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS UpdateOperationV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "0",
  "message": null,
  "success": true
}
```

## 常见错误码

该云服务暂无内置错误码数据。
