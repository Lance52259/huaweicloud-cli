# UploadPlugin

该接口用将obs桶中的插件上传到集群中。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{projectId}}/clusters/{{clusterId}}/plugin/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterId
    required    string    path    指定待更改集群名称的集群ID。
  --projectId
    required    string    path    项目ID。获取方法请参见[获取项目ID和名称](css_03_0071.xml)。
  --bucketName
    required    string    body    obs桶名称。
  --pluginObject
    required    string    body    插件名称。
```

## 请求示例

1. 执行 `hcloud CSS UploadPlugin/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UploadPlugin/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucketName": "value",
    "pluginObject": "value"
  },
  "path": {
    "clusterId": "value",
    "projectId": "value"
  }
}
```

```bash
hcloud CSS UploadPlugin/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
