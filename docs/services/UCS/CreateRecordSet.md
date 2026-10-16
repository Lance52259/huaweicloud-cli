# CreateRecordSet

创建域名解析记录集

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/traffic/recordsets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Zone-ID
    required    string    header    DNS区域ID
  --X-Zone-Project-ID
    required    string    header    项目ID
  --[N].line
    optional    string    body    解析线路ID
  --[N].name
    optional    string    body    域名，后缀需以zone name结束且为FQDN（即以“.”号结束的完整主机名）
  --[N].records.[N]
    optional    array<string>    body    解析记录的值，不同类型解析记录对应的值的规则不同
  --[N].ttl
    optional    integer    body    解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位
  --[N].type
    optional    string    body    Record Set的类型， 取值范围：A、CNAME
  --[N].weight
    optional    integer    body    解析记录的权重
```

## 请求示例

1. 执行 `hcloud UCS CreateRecordSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateRecordSet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "line": "value",
    "name": "value",
    "records": [
      {}
    ],
    "ttl": 1,
    "type": "value",
    "weight": 1
  }
}
```

```bash
hcloud UCS CreateRecordSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  [N].id
    string    记录集id
  [N].description
    string    描述信息
  [N].zone_id
    string    可用区id
  [N].zone_name
    string    可用区名称
  [N].type
    string    记录类型
  [N].project_id
    string    项目id
  [N].name
    string    记录集名称
  [N].ttl
    integer    生存时间
  [N].records.[N]
    array<string>    记录信息
  [N].weight
    integer    比例
  [N].line
    string    解析线路ID
  [N].create_at
    string    创建时间
  [N].update_at
    string    更新时间
  [N].default
    boolean    是否为默认记录集合
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "create_at": "",
    "default": false,
    "description": "",
    "id": "ff80808299859ea0019a6da52d3e7bb3",
    "line": "default_view",
    "name": "xxx.test1110.com.",
    "project_id": "05495693df80d3c92fa1c01795c2be02",
    "records": [
      "172.18.0.200"
    ],
    "ttl": 300,
    "type": "A",
    "update_at": "",
    "weight": 1,
    "zone_id": "ff80808299859ea0019a6d1206716694",
    "zone_name": "test1110.com."
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
