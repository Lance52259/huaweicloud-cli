# CreateIpGroup

创建IP地址组。
该接口属于异步接口，会先返回一个IP地址组ID，但后台的创建任务仍在执行；可以使用查询IP地址组详情接口查询状态，当IP地址组状态为ACTIVE时，表示IP地址组创建完成。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/ip-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ip_group.name
    required    string    body    IP地址组名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  --ip_group.description
    optional    string    body    IP地址组的描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  --ip_group.ip_list.[N].cidr
    optional    string    body    IP地址组中的IP网段，cidr格式。
  --ip_group.ip_list.[N].description
    optional    string    body    IP地址组中的IP网段描述，取值范围：0~255个字符之间，禁止输入字符：<>。
```

## 请求示例

1. 执行 `hcloud GA CreateIpGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateIpGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ip_group": {
      "description": "value",
      "ip_list": [
        {
          "cidr": "value",
          "description": "value"
        }
      ],
      "name": "value"
    }
  }
}
```

```bash
hcloud GA CreateIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "ip_group": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "ip-group description",
    "id": "e8996cd6-28cf-4ff2-951e-fa8ac895a6cd",
    "ip_list": [
      {
        "cidr": "127.0.0.0/24",
        "created_at": "2019-01-08T01:21:37.151Z",
        "description": "cidr description"
      }
    ],
    "name": "ip-group-name",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
