# ApplyInternet

开通上网功能。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/internet`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_size
    required    integer    body    带宽大小。
  --eip_charge_mode
    required    string    body    traffic（按流量计费），bandwidth（按带宽计费）。
  --nat_spec
    required    string    body    公网NAT网关的规格，1：小型，2：中型，3：大型，4：超大型。
  --subnet_id
    required    string    body    子网的id。
  --vpc_id
    required    string    body    vpc的id。
  --eip_name
    optional    string    body    eip名称，默认值：eip-workspace。
  --eip_type
    optional    string    body    EIP的类型。
  --enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --nat_id
    optional    string    body    nat的id，有传则使用该NAT，否则新建。
  --nat_name
    optional    string    body    nat名称，默认值：nat-workspace。
```

## 请求示例

1. 执行 `hcloud Workspace ApplyInternet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ApplyInternet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_size": 1,
    "eip_charge_mode": "value",
    "eip_name": "value",
    "eip_type": "value",
    "enterprise_project_id": "value",
    "nat_id": "value",
    "nat_name": "value",
    "nat_spec": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ApplyInternet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
