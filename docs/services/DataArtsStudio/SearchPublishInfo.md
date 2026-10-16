# SearchPublishInfo

查看API在不同集群上的发布信息。  
API在集群上进行过操作后会存在发布信息，例如调试、注册类发布等。


- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/apis/{{api_id}}/publish-info`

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
  --api_id
    required    string    path    api编号。
  --limit
    optional    integer    query    limit。
  --offset
    optional    integer    query    offset。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio SearchPublishInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio SearchPublishInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "api_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio SearchPublishInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  publish_messages.[N].id
    string    发布编号
  publish_messages.[N].api_id
    string    api编号
  publish_messages.[N].instance_id
    string    集群编号
  publish_messages.[N].instance_name
    string    集群名称
  publish_messages.[N].api_status
    string    api状态
  publish_messages.[N].api_debug
    string    api调试状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publish_messages": [
    {
      "api_debug": "API_DEBUG_WAITING",
      "api_id": "47046fe7830c1be77cb0dc23bd86afa5",
      "api_status": "API_STATUS_CREATED",
      "id": "343a6d4c0ad108376ebd060c9c33cc33",
      "instance_id": "c2e27497562ed193583378e052248003",
      "instance_name": "cluster_test_001"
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
