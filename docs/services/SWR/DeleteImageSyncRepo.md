# DeleteImageSyncRepo

根据目标区域、目标组织删除指定的镜像自动同步任务。

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`DELETE /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/sync_repo`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --remoteNamespace
    required    string    body    目标组织
  --remoteRegionId
    required    string    body    目标region ID。
```

## 请求示例

1. 执行 `hcloud SWR DeleteImageSyncRepo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR DeleteImageSyncRepo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "remoteNamespace": "value",
    "remoteRegionId": "value"
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

```bash
hcloud SWR DeleteImageSyncRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
