# CreateVpcEndpoint

创建下沉入口。（该功能目前仅支持华北-北京四、华东-上海一、华东-上海二、西南-贵阳一）

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/vpc-endpoint`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subnet_id
    required    string    body    对接EP使用的租户子网ID
  --vpc_id
    required    string    body    对接EP使用的租户VPCID
  --flavor
    optional    string    body    选定EP的规格，默认为大规格
  --xrole
    optional    string    body    制作EP时使用的租户委托名称
```

## 请求示例

1. 执行 `hcloud FunctionGraph CreateVpcEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph CreateVpcEndpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "flavor": "value",
    "subnet_id": "value",
    "vpc_id": "value",
    "xrole": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph CreateVpcEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  endpoints.[N]
    array<string>    Ip列表
  address
    string    域名地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "address": "https://xx",
  "endpoints": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
