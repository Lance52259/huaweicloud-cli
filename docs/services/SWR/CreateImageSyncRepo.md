# CreateImageSyncRepo

创建镜像自动同步任务，帮助您把最新推送的镜像自动同步到其他区域镜像仓库内。 镜像自动同步帮助您把最新推送的镜像自动同步到其他区域镜像仓库内，后期镜像有更新时，目标仓库的镜像也会自动更新，但已有的镜像不会自动同步。已有镜像的同步需要手动操作，详情请参见手动同步镜像。

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/sync_repo`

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
  --override
    optional    boolean    body    是否覆盖，默认为false
  --syncAuto
    optional    boolean    body    自动同步，默认为false
```

## 请求示例

1. 执行 `hcloud SWR CreateImageSyncRepo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR CreateImageSyncRepo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "override": true,
    "remoteNamespace": "value",
    "remoteRegionId": "value",
    "syncAuto": true
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

```bash
hcloud SWR CreateImageSyncRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
