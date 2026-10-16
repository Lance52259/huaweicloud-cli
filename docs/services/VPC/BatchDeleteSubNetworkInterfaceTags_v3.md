# BatchDeleteSubNetworkInterfaceTags

为指定的辅助弹性网卡资源实例批量删除标签。
此接口为幂等接口：删除时，如果删除的标签不存在，默认处理成功；删除时不对标签字符集范围做校验。删除时tags结构体不能缺失，key不能为空，或者空字符串。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/sub-network-interfaces/{{sub_network_interface_id}}/tags/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sub_network_interface_id
    required    string    path    **参数解释**：
    辅助弹性网卡唯一标识。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --tags.[N].key
    required    string    body    功能说明：标签键
    约束：同一资源的key值不能重复。
  --sys_tags.[N].key
    optional    string    body    功能说明：标签键
    约束：同一资源的key值不能重复。
  --sys_tags.[N].value
    optional    string    body    功能说明：标签值
  --tags.[N].value
    optional    string    body    功能说明：标签值
```

## 请求示例

1. 执行 `hcloud VPC BatchDeleteSubNetworkInterfaceTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC BatchDeleteSubNetworkInterfaceTags/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "sub_network_interface_id": "value"
  }
}
```

```bash
hcloud VPC BatchDeleteSubNetworkInterfaceTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
