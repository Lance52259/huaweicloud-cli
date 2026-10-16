# UpdateServerlessComputeAbilityPolicy

设置Serverless算力策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3.1/{{project_id}}/instances/{{instance_id}}/serverless/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --max_vcpus
    required    string    body    **参数解释**：
    
    单节点VCPUs伸缩上限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    ≥4。取值范围可根据[查询数据库规格](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlFlavors.html)接口获取。
    
    **默认取值**：
    
    不涉及。
  --min_vcpus
    required    string    body    **参数解释**：
    
    单节点VCPUs伸缩下限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    取值范围可根据[查询数据库规格](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlFlavors.html)接口获取。
    
    **默认取值**：
    
    不涉及。
  --max_readonly_node_count
    optional    integer    body    **参数解释**：
    
    只读节点数量上限。
    
    **约束限制**：
    
    开启增删只读节点时才会生效, 且开启增删只读节点时该参数必选。
    
    **取值范围**：
    
    2-7。
    
    **默认取值**：
    
    不涉及。
  --min_readonly_node_count
    optional    integer    body    **参数解释**：
    
    只读节点数量上限。
    
    **约束限制**：
    
    开启增删只读节点时才会生效, 且开启增删只读节点时该参数必选。
    
    **取值范围**：
    
    1-6。
    
    **默认取值**：
    
    不涉及。
  --need_update_nodes_compute_ability
    optional    boolean    body    **参数解释**：
    
    节点算力同步，修改算力范围的同时，是否将小于最小算力的节点的当前算力同步至最小算力。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - true: 节点算力同步。
    - false: 节点算力不同步。
    
    **默认取值**：
    false。
  --scale_out_switch
    optional    boolean    body    **参数解释**：
    
    是否增删只读节点。
    
    **约束限制**：
    
    - 存在数据库代理时，才可以使用增删只读节点功能。
    
    - 使用增删节点功能时，避免使用读内网地址连接应用。
    
    - 打开增删只读节点后，数据库代理的路由模式会变为负载均衡模式。
    
    **取值范围**：
    - true: 开启增删只读节点。
    - false: 不开启增删只读节点。
    
    **默认取值**：
    
    false。
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateServerlessComputeAbilityPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateServerlessComputeAbilityPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "max_readonly_node_count": 1,
    "max_vcpus": "value",
    "min_readonly_node_count": 1,
    "min_vcpus": "value",
    "need_update_nodes_compute_ability": true,
    "scale_out_switch": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateServerlessComputeAbilityPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
