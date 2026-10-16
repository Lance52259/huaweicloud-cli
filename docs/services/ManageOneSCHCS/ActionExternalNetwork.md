# ActionExternalNetwork

关联外部网络。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/orchestration/v3.0/fcvpc/available-external-networks/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --vdc_id
    required    string    body    VDC ID。
  --associate_external_networks.[N]
    optional    array<string>    body    批量关联的外部网络ID。
  --unassociate_all
    optional    boolean    body    去关联所有外部网络。
  --unassociate_external_networks.[N]
    optional    array<string>    body    批量去关联的外部网络ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ActionExternalNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ActionExternalNetwork --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "associate_external_networks": [
      {}
    ],
    "cloud_infra_id": "value",
    "unassociate_all": true,
    "unassociate_external_networks": [
      {}
    ],
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ActionExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
