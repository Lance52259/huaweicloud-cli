# CreateAccelerator

创建全球加速器。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/accelerators`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --accelerator.enterprise_project_id
    required    string    body    租户的企业项目ID，最大长度36个字符，带"-"连字符的UUID格式，或者是字符串"0"。"0"表示默认企业项目。
  --accelerator.ip_sets.[N].area
    required    string    body    地区，取值：
    - OUTOFCM：中国大陆以外
    - CM：中国大陆
  --accelerator.ip_sets.[N].ip_type
    required    string    body    IP地址类型。
    约束限制：
    支持单独配置IPV4或同时配置IPV4和IPV6。
    取值范围：IPV4、IPV6
  --accelerator.name
    required    string    body    全球加速器名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  --accelerator.description
    optional    string    body    全球加速器描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  --accelerator.tags.[N].key
    optional    string    body    标签键，取值范围：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : = + - @。
    - _sys_开头属于系统标签，租户不能输入。
  --accelerator.tags.[N].value
    optional    string    body    标签值，取值范围：
    - 长度0~255个字符（中文也可以输入255个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : / = + - @。
    - 资源标签值可以为空（empty or null）。
```

## 请求示例

1. 执行 `hcloud GA CreateAccelerator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateAccelerator --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "accelerator": {
      "description": "value",
      "enterprise_project_id": "value",
      "ip_sets": [
        {
          "area": "value",
          "ip_type": "value"
        }
      ],
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  }
}
```

```bash
hcloud GA CreateAccelerator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "accelerator": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "accelerator description",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "flavor_id": "00000000-0000-0000-0000-000000000000",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "ip_sets": [
      {
        "area": "OUTOFCM",
        "ip_address": "208.188.100.1",
        "ip_type": "IPV4"
      }
    ],
    "name": "acceleratorName",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "tagKey",
        "value": "tagValue"
      }
    ],
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
