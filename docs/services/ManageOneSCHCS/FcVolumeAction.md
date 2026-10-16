# FcVolumeAction

把云硬盘挂载到云主机上，或者从云主机中卸载云硬盘


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcevs/volumes/{{volume_id}}/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --volume_id
    required    string    path    云硬盘ID。
  --action
    required    string    body    操作类型，有效值为：挂载：attach 卸载：detach。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --vm_id.[N]
    required    array<string>    body    云主机ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS FcVolumeAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS FcVolumeAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "cloud_infra_id": "value",
    "vm_id": [
      {}
    ]
  },
  "path": {
    "volume_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS FcVolumeAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "1111111111111"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
