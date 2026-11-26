# UpdateServerlessComputeAbilityPolicy

设置Serverless算力策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3.1/{{project_id}}/instances/{{instance_id}}/serverless/policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB UpdateServerlessComputeAbilityPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateServerlessComputeAbilityPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB UpdateServerlessComputeAbilityPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
