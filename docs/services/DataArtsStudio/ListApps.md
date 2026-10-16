# ListApps

查询应用列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/apps`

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
  --app_type
    optional    string    query    应用类型。
  --limit
    optional    integer    query    limit。
  --name
    optional    string    query    应用名称。
  --offset
    optional    integer    query    offset。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListApps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListApps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio ListApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  apps.[N].id
    string    应用编号
  apps.[N].name
    string    应用名称
  apps.[N].description
    string    应用描述
  apps.[N].app_key
    string    应用key
  apps.[N].app_secret
    string    应用secret
  apps.[N].register_time
    integer    创建时间
  apps.[N].update_time
    integer    更新时间
  apps.[N].create_user
    string    创建者
  apps.[N].update_user
    string    更新者
  apps.[N].app_type
    string    应用类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "app_key": "fbbf9462bb434cb4a13ee7d2bb70c418",
      "app_secret": "c1245f01937442e098ffa6ff134cb3dc",
      "app_type": "APP",
      "create_user": "create_user",
      "description": "This is the app's description.",
      "id": "908489209a320df61607355c57c82882",
      "name": "app_test_001",
      "register_time": 1578284788000,
      "update_time": 1578284788000,
      "update_user": "update_user"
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
