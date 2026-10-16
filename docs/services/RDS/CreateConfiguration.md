# CreateConfiguration

创建参数模板。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --datastore.type
    required    string    body    数据库引擎，不区分大小写：
    - MySQL
    - PostgreSQL
    - SQLServer
    - MariaDB
  --datastore.version
    required    string    body    数据库版本。
    
    - MySQL引擎支持5.6、5.7、8.0版本。取值示例：5.7。具有相应权限的用户才可使用8.0，您可联系华为云客服人员申请。
    - PostgreSQL引擎支持9.5、9.6、10、11版本。取值示例：9.6。
    - Microsoft SQL Server：仅支持2017 企业版、2017 标准版、2017 web版、2014 标准版、2014 企业版、2016 标准版、2016 企业版、2012 企业版、2012 标准版、2012 web版、2008 R2 企业版、2008 R2 web版、2014 web版、2016 web版。取值示例2014_SE。 例如：2017标准版可填写2017_SE，2017企业版可填写2017_EE，2017web版可以填写2017_WEB
  --name
    required    string    body    参数模板名称。最长64个字符，只允许大写字母、小写字母、数字、和“-_.”特殊字符。
  --description
    optional    string    body    参数模板描述。最长256个字符，不支持>!<"&'=特殊字符。默认为空。
  --values.{*}
    optional    string    body    参数值对象，用户基于默认参数模板自定义的参数值。为空时不修改参数值。
    
    - key：参数名称，"max_connections":"10"。为空时不修改参数值，key不为空时value也不可为空。
    - value：参数值，"max_connections":"10"。
```

## 请求示例

1. 执行 `hcloud RDS CreateConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datastore": {
      "type": "value",
      "version": "value"
    },
    "description": "value",
    "name": "value",
    "values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreateConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration": {
    "created": "2017-04-09T08:27:56+0800",
    "datastore_name": "mysql",
    "datastore_version_name": "5.6",
    "description": "configuration_test",
    "id": "463b4b58-d0e8-4e2b-9560-5dea4552fde9",
    "name": "configuration_test",
    "updated": "2017-04-09T08:27:56+0800"
  }
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
