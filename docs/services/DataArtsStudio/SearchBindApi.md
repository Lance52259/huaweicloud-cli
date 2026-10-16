# SearchBindApi

查询APP已拥有授权的API。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/authorize/apps/{{app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --app_id
    required    string    path    app编号。
  --limit
    optional    integer    query    查询条数, 即查询Y条数据。
  --offset
    optional    integer    query    查询起始坐标, 即跳过前X条数据。仅支持0或limit的整数倍，不满足则向下取整。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio SearchBindApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio SearchBindApi --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio SearchBindApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    应用已绑定的api总个数
  records.[N].id
    string    API ID
  records.[N].name
    string    API名称
  records.[N].description
    string    API描述
  records.[N].approval_time
    integer    审核时间
  records.[N].manager
    string    API 审核人名称
  records.[N].deadline
    integer    使用截止时间
  records.[N].relationship_type
    string    绑定关系
  records.[N].static_params.[N].para_name
    string    静态参数名
  records.[N].static_params.[N].para_value
    string    静态参数值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "approval_time": 1578897421000,
      "deadline": 1580452617000,
      "description": "test api",
      "id": "2342936b7862317d0a81bfcfb657f243",
      "manager": "admin",
      "name": "testApi"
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
