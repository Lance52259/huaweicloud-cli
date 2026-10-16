# CountInstancesByTag

统计符合标签条件的实例数量。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cbs/instance/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --matches.[N].key
    optional    string    body    键。第一期限定为resource_name,后续扩展。
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符 。不校验字符集范。。
  --not_tags.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --not_tags_any.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --sys_tags.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --sys_tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --tags.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --tags_any.[N].key
    optional    string    body    键。
    
    > 说明：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
    - _sys_开头属于系统标签，租户不能输入
    - 建议正则：^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    
    > 说明：
    - 长度0~255个字符（中文也可以输入255个字符）
    - 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @ 建议正则：^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - 资源标签值可以为空（empty or null）
    - 预定义标签值不可以为空
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源。
    
    此时忽略 “tags”、“tags_any”、“not_tags”、“not_tags_any”字段。
```

## 请求示例

1. 执行 `hcloud CBH CountInstancesByTag/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBH CountInstancesByTag/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBH CountInstancesByTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1000
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
