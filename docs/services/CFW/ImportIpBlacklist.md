# ImportIpBlacklist

此接口用来导入IP黑名单，IP列表保存在request的body中，IP列表支持的格式如下：
单个IP地址，例如：100.1.1.10
连续的IP地址段，例如：80.1.1.3-80.1.1.30
掩码格式的网段，例如：6.6.6.0/24

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/ptf/ip-blacklist/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CFW ImportIpBlacklist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ImportIpBlacklist --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add_type": 1,
    "effect_scope": [
      {}
    ],
    "ip_blacklist": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW ImportIpBlacklist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
