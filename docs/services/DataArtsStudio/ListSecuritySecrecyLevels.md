# ListSecuritySecrecyLevels

获取密级

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/data-classification/secrecy-level`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --desc
    optional    boolean    query    排序规则
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序字段, createdAt, createdBy, updatedAt, updatedBy, name, description
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecuritySecrecyLevels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecuritySecrecyLevels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desc": true,
    "limit": 1,
    "offset": 1,
    "order_by": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecuritySecrecyLevels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条数
  content.[N].secrecy_level_id
    string    密级id
  content.[N].secrecy_level_name
    string    密级名称
  content.[N].secrecy_level_number
    integer    密级等级
  content.[N].description
    string    密级描述
  content.[N].created_by
    string    创建者
  content.[N].created_at
    integer    创建时间
  content.[N].updated_by
    string    更新者
  content.[N].updated_at
    integer    更新时间
  content.[N].instance_id
    string    DataArts实例ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": [
    {
      "created_at": 1668998595733,
      "created_by": "ei_dayu_xxxxxx_01",
      "description": "test secrecy level",
      "instance_id": "ff1b509366614b23a51866233c696501",
      "secrecy_level_id": "8a948095841c87e90184980d01a20000",
      "secrecy_level_name": "test_secrecy_level",
      "secrecy_level_number": 1,
      "updated_at": 1709558070704,
      "updated_by": "ei_dayu_xxxxxx_01"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
