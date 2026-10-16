# ChangeVpc

云服务器切换虚拟私有云。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/{{server_id}}/changevpc`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --vpc_id
    required    string    body    虚拟机私有云ID
  --nic.ip_address
    optional    string    body    P地址，无该参数表示自动分配IP地址
  --nic.port_id
    optional    string    body    网卡ID，UUID格式。 当该字段不为空时，表示挂载指定的网卡。port_id和subnet_id不能同时为空。
    网卡ID可以从虚拟私有云的“查询端口列表”章节查询到。
    约束：
    网卡必须带有安全组。
    网卡状态必须为DOWN。
    网卡的vpcid必须和传入的vpcid一致。
    当port_id和subnet_id同时存在的时候，优先使用port_id。当选择port_id不为空时，代表此时使用的是弹性网卡，此时security_groups和ip_address等参数不生效。
  --nic.security_groups.[N].id
    optional    string    body    安全组id
  --nic.subnet_id
    optional    string    body    云服务器云主机添加网卡的信息。
    需要指定云服务器云主机所属虚拟私有云下已创建的网络（network）的ID，UUID格式。
```

## 请求示例

1. 执行 `hcloud ECS ChangeVpc --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ChangeVpc --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nic": {
      "ip_address": "value",
      "port_id": "value",
      "security_groups": [
        {
          "id": "value"
        }
      ],
      "subnet_id": "value"
    },
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS ChangeVpc --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
