# UpdateAccessPolicy

该接口用于更新指定接入策略。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/access-policy/{{access_policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_policy_id
    required    string    path    接入策略id。
  --ip_white_list.[N].ip_address
    optional    string    body    ip地址。
  --ip_white_list.[N].subnet_mask
    optional    string    body    子网掩码。
  --is_block_all
    optional    boolean    body    IP白名单是否禁止所有Ip接入。
  --is_enable
    optional    boolean    body    IP白名单是否生效。
  --operation_type
    optional    string    body    操作类别。
    * ADD_IP： 添加IP
    * DELETE_IP： 删除IP
```

## 请求示例

1. 执行 `hcloud Workspace UpdateAccessPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateAccessPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ip_white_list": [
      {
        "ip_address": "value",
        "subnet_mask": "value"
      }
    ],
    "is_block_all": true,
    "is_enable": true,
    "operation_type": "value"
  },
  "path": {
    "access_policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
