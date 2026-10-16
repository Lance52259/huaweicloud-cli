# ListHtapDataStore

HTAP引擎资源查询。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/htap/datastores/{{engine_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --engine_name
    required    string    path    HTAP引擎名。
    取值范围：
    - star-rocks
    - click-house
```

## 请求示例

```bash
hcloud GaussDB ListHtapDataStore --cli-profile=profileName --project_id=value --engine_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datastores.[N].id
    string    数据库版本ID，该字段不会有重复。
  datastores.[N].name
    string    数据库版本号，只返回两位数的大版本号。
  datastores.[N].kernel_version
    string    数据库内核版本号，返回完整的四位版本号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datastores": [
    {
      "id": "38197973-8895-36ed-b853-52daeefb6d3a",
      "kernel_version": "3.1.6.0",
      "name": "3.1"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280235",
  "error_msg": "Invalid database type."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
