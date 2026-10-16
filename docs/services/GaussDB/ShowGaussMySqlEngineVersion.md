# ShowGaussMySqlEngineVersion

获取指定数据库引擎对应的数据库版本信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/datastores/{{database_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --database_name
    required    string    path    数据库引擎。支持的引擎如下，不区分大小写：gaussdb-mysql。
```

## 请求示例

```bash
hcloud GaussDB ShowGaussMySqlEngineVersion --cli-profile=profileName --project_id=value --database_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datastores.[N].id
    string    数据库版本ID，该字段不会有重复
  datastores.[N].name
    string    数据库版本号，只返回两位数的大版本号
  datastores.[N].version
    string    兼容的开源数据库版本号，返回三位开源版本号。
  datastores.[N].kernel_version
    string    数据库版本号，返回完整的四位版本号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datastores": [
    {
      "id": "87620726-6802-46c0-9028-a8785e1f1921",
      "kernel_version": "2.0.28.18",
      "name": "8.0",
      "version": "8.0.22"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
