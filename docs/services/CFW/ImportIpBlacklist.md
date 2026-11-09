# ImportIpBlacklist

此接口用来导入IP黑名单，IP列表保存在request的body中，IP列表支持的格式如下：
单个IP地址，例如：100.1.1.10
连续的IP地址段，例如：80.1.1.3-80.1.1.30
掩码格式的网段，例如：6.6.6.0/24

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/ptf/ip-blacklist/import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --add_type
    optional    integer    body    IP黑名单导入的方式，0表示增量导入，在原来的基础上追加；1表示全量导入，新导入的IP黑名单会覆盖已有的IP黑名单
  --effect_scope.[N]
    optional    array<integer>    body    生效范围，1表示生效范围为eip, 2表示生效范围为nat, [1 2]表示 生效范围为eip和nat
  --ip_blacklist
    optional    string    body    IP列表，当前支持不同的IP地址之间使用“,” 、“ ”、“;”、“\r\n”、“\n”、“\t”等分割符进行分割。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW ImportIpBlacklist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ImportIpBlacklist --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_type": 0,
    "effect_scope": [
      {}
    ],
    "ip_blacklist": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fw_instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW ImportIpBlacklist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
