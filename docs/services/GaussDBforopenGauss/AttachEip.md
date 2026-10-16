# AttachEip

实例下的节点绑定弹性公网IP/解绑弹性公网IP

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/public-ip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --node_id
    required    string    path    节点ID
  --action
    required    string    body    操作标识。取值：
    - BIND，表示绑定弹性公网IP。
    - UNBIND，表示解绑弹性公网IP。
  --public_ip
    required    string    body    弹性公网IP
  --public_ip_id
    required    string    body    弹性公网IP的ID
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss AttachEip --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss AttachEip --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "public_ip": "value",
    "public_ip_id": "value"
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss AttachEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    工作流id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "08fd4e5cca80d31c2fc7c014232b2611"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
