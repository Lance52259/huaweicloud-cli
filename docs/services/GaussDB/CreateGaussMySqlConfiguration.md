# CreateGaussMySqlConfiguration

创建参数模板信息，包含参数模板名称、描述、数据库版本信息、参数值。

- 云服务：GaussDB（GaussDB）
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
    optional    string    header    语言。
  --name
    required    string    body    参数模板名称。
    
    取值范围：长度1到64个字符之间，区分大小写字母，可包含字母、数字、中划线、下划线或句点，不能包含其他特殊字符。
  --datastore.type
    optional    string    body    数据库引擎，现在只支持gaussdb-mysql
  --datastore.version
    optional    string    body    数据库版本。数据库支持的详细版本信息，可调用查询数据库引擎的版本接口获取。
  --description
    optional    string    body    参数模板描述。默认为空。
    
    取值范围：长度不超过256个字符，且不能包含回车和特殊字符 ! < " = ' > &
  --parameter_values.{*}
    optional    string    body    参数名和参数值映射关系。用户可以基于默认参数模板的参数，自定义的参数值。
```

## 请求示例

1. 执行 `hcloud GaussDB CreateGaussMySqlConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateGaussMySqlConfiguration --skeleton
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
    "parameter_values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateGaussMySqlConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations.id
    string    参数组ID。
  configurations.name
    string    参数组名称。
  configurations.description
    string    参数组描述。
  configurations.datastore.type
    string    数据库引擎，现在只支持gaussdb-mysql
  configurations.datastore.version
    string    数据库版本。数据库支持的详细版本信息，可调用查询数据库引擎的版本接口获取。
  configurations.created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量。
  configurations.updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": {
    "created": "2022-05-15T11:53:34+0000",
    "datastore": {
      "type": "gaussdb-mysql",
      "version": "8.0"
    },
    "description": "parameter1",
    "id": "887ea0d1bb0843c49e8d8e5a09a95652pr07",
    "name": "myparameter",
    "updated": "2022-05-15T11:53:34+0000"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
