# ListVpcs

获取虚拟私有云的列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/vpcs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    optional    string    query    通过ID查询
  --limit
    optional    integer    query    查询返回虚拟私有云列表数量。
  --name
    optional    string    query    通过name查询
  --offset
    optional    integer    query    查询的偏移量。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEC ListVpcs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListVpcs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC ListVpcs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    虚拟私有云的总数。
  vpcs.[N].id
    string    虚拟私有云的ID。
  vpcs.[N].name
    string    虚拟私有云名称
    
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
    
    约束：同一个帐号下的名称不能重复
  vpcs.[N].cidr
    string    虚拟私有云下可用子网的范围
    
    取值范围：
    10.0.0.0/8~24
    172.16.0.0/12~24
    192.168.0.0/16~24
    
    约束：必须是cidr格式，例如:192.168.0.0/16
  vpcs.[N].mode
    string    虚拟私有云的模式。
  vpcs.[N].subnet_num
    integer    子网的数目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "vpcs": [
    {
      "cidr": "192.168.2.0/21",
      "id": "ab96424b-aba2-4b08-b534-25e2dbd89519",
      "mode": "SYSTEM",
      "name": "dc_vpc_001",
      "subnet_num": 4
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
