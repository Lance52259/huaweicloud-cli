# CreateVpcEndpoint

创建VPC终端节点。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/host-management/vpc-endpointes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id_list.[N]
    optional    array<string>    body    **参数解释**
    主机id列表
    **约束限制**:
    不涉及
    **取值范围**
    字符长度1-256位
    **默认取值**:
    不涉及
  --vpc_list.[N].subnet_id_list.[N]
    optional    array<string>    body    子网id
  --vpc_list.[N].vpc_id
    optional    string    body    **参数解释**
    Vpc标识ID
    **约束限制**:
    不涉及
    **取值范围**
    字符长度1-256位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS CreateVpcEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateVpcEndpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "host_id_list": [
      {}
    ],
    "vpc_list": [
      {
        "subnet_id_list": [
          {}
        ],
        "vpc_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud HSS CreateVpcEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
