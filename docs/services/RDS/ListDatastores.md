# ListDatastores

查询数据库引擎的版本。

- 云服务：RDS（RDS）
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
    optional    string    header    语言
  --database_name
    required    string    path    数据库引擎。支持的引擎如下，不区分大小写：
    MySQL
    PostgreSQL
    SQLServer
```

## 请求示例

```bash
hcloud RDS ListDatastores --cli-profile=profileName --project_id=value --database_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dataStores": [
    {
      "id": "87620726-6802-46c0-9028-a8785e1f1921",
      "name": "8.0.21"
    },
    {
      "id": "87620726-6802-46c0-9028-a8785e1f1922",
      "name": "5.7.33"
    },
    {
      "id": "e8a8b8cc-63f8-4fb5-8d4a-24c502317a62",
      "name": "5.6.51"
    }
  ]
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
