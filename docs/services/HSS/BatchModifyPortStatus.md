# BatchModifyPortStatus

修改开放端口状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/asset/batch-modify-port-status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    required    string    query    **参数解释**:
    资产类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机资产
    - container：容器资产
    - serverless：Serverless安全场景
    
    **默认取值**:
    host
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --data_list.[N].agent_id
    optional    string    body    **参数解释**:
    agent id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --data_list.[N].container_id
    optional    string    body    **参数解释**:
    容器id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --data_list.[N].host_id
    optional    string    body    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --data_list.[N].port
    optional    integer    body    **参数解释**:
    本地端口号
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2147483647
    **默认取值**:
    不涉及
  --data_list.[N].port_type
    optional    string    body    **参数解释**:
    端口类型
    **约束限制**:
    不涉及
    **取值范围**:
    - TCP
    - UDP
    
    **默认取值**:
    不涉及
  --operate_type
    optional    string    body    **参数解释**:
    端口状态，是否忽略
    **约束限制**:
    不涉及
    **取值范围**:
    - ignore：忽略
    - not_ignore：取消忽略
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS BatchModifyPortStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchModifyPortStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_list": [
      {
        "agent_id": "",
        "container_id": "string",
        "host_id": "string",
        "port": 0,
        "port_type": "string"
      }
    ],
    "operate_type": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS BatchModifyPortStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
