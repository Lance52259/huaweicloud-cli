# StartVpcep

该接口用于开启终端节点服务。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/vpcepservice/open`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定开启终端节点的集群ID。
  --dualstack_enable
    optional    boolean    body    是否开启IPv4/IPv6双栈网络，仅支持在创建专业型终端节点时开启双栈网络，且集群的VPC子网支持IPv6。
    - true：开启。
    - false：不开启。
  --endpoint_with_dns_name
    optional    boolean    body    是否开启内网域名。
    - true：开启。
    - false：不开启。
  --profession_vpcep
    optional    boolean    body    创建专业型终端节点。
    - true：开启。
    - false：不开启。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSS StartVpcep/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS StartVpcep/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dualstack_enable": true,
    "endpoint_with_dns_name": "true",
    "profession_vpcep": true
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS StartVpcep/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action
    string    操作行为。固定为：createVpcepservice，表示已开启终端节点。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "createVpcepservice"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
