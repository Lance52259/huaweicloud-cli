# CreateProtectionGroup

创建保护组。
说明：
本接口为异步接口，调用成功只是表示请求下发，创建结果需要通过“查询job状态”接口获取

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/server-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group.domain_id
    required    string    body    指定双活域的ID。
  --server_group.name
    required    string    body    指定保护组的名称，最大支持长度为64个字节。只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
  --server_group.source_availability_zone
    required    string    body    指定保护组的生产站点可用区名称。
  --server_group.source_vpc_id
    required    string    body    生产站点虚拟私有云ID。
  --server_group.target_availability_zone
    required    string    body    指定保护组的容灾站点可用区名称。
  --server_group.description
    optional    string    body    指定保护组的描述，最大支持长度为64个字节。不能包含左尖括号（<）或右尖括号（>）。
  --server_group.dr_type
    optional    string    body    部署模式。默认值为“migration”，migration表示VPC内迁移。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SDRS CreateProtectionGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS CreateProtectionGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "server_group": {
      "description": "string",
      "domain_id": "string",
      "dr_type": "migration",
      "name": "string",
      "source_availability_zone": "string",
      "source_vpc_id": "string",
      "target_availability_zone": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SDRS CreateProtectionGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0000000062db92d70162db9d200f000a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
