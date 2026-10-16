# ShowPolicyGeoipMap

查询地理位置选项的详细信息。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/tag/geoip/map`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --lang
    optional    string    query    **参数解释：**
    语言类型
    **约束限制：**
    不涉及
    **取值范围：**
    - cn 中文
    - en 英文
    **默认取值：**
    cn
```

## 请求示例

```bash
hcloud WAF ShowPolicyGeoipMap --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  continent
    object    **参数解释：**
    各个洲上的国家名称分布信息
    **取值范围：**
    不涉及
  geomap
    object    **参数解释：**
    key值为各个国家的简称（AB和AB2除外，AB表示海外及港澳台，AB2表示海外），当key为CN时，里面是数组内容为各个省份的简称
    **取值范围：**
    不涉及
  locale
    object    **参数解释：**
    geomap中的值对应语言的显示名称
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "continent": {
    "south_america": [
      "Colombia"
    ]
  },
  "geomap": {
    "CN": [
      "BJ",
      "SH",
      "TJ"
    ]
  },
  "locale": {
    "Afghanistan": "阿富汗",
    "Ahvenanmaa": "阿波美南马"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
