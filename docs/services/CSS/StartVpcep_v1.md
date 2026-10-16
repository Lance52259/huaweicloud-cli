# StartVpcep

该接口用于开启终端节点服务。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/vpcepservice/open`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CSS StartVpcep/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS StartVpcep/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dualstack_enable": true,
    "endpoint_with_dns_name": true,
    "profession_vpcep": true
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS StartVpcep/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
