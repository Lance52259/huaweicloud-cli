# CreateClusterDns

为指定集群申请域名。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/dns`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --name
    required    string    body    **参数解释**：
    待创建的域名。
    **取值范围**：
    不涉及。
  --ttl
    required    integer    body    **参数解释**：
    用于填写默认生成的SOA记录中有效缓存时间，以秒为单位。默认值为300s。
    **取值范围**：
    300~2147483647。
  --type
    required    string    body    **参数解释**：
    域名类型。
    **取值范围**：
    public：公网域名。
    private：内网域名。
```

## 请求示例

1. 执行 `hcloud DWS CreateClusterDns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateClusterDns --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "ttl": 1,
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS CreateClusterDns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
