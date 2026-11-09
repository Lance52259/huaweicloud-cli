# ApplyInternet

开通上网功能。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/internet`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ApplyInternet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ApplyInternet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bandwidth_size": 0,
    "eip_charge_mode": "string",
    "eip_name": "string",
    "eip_type": "string",
    "enterprise_project_id": "string",
    "nat_id": "string",
    "nat_name": "string",
    "nat_spec": "string",
    "subnet_id": "string",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ApplyInternet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
