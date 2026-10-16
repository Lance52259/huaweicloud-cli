# ShowEncryptdatas

查询加密数据详情

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edm/encryptdatas/{{encryptdata_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --encryptdata_id
    required    string    path    加密数据ID
```

## 请求示例

```bash
hcloud IEF ShowEncryptdatas --cli-profile=profileName --project_id=value --encryptdata_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  encrypt_data.id
    string    加密数据ID
  encrypt_data.name
    string    加密数据名称
  encrypt_data.description
    string    加密数据描述
  encrypt_data.config.[N].name
    string    加密数据项键名，小写英文字母、数字、中划线，以小写字母或数字开头，最大长度为32个字符，不能为空
  encrypt_data.config.[N].value
    string    加密数据项键值
  encrypt_data.config.[N].is_encrypted
    boolean    加密数据项键值是否已加密，默认为true
  encrypt_data.project_id
    string    项目ID
  encrypt_data.ief_instance_id
    string    铂金版实例ID，专业版实例为default
  encrypt_data.domain_id
    string    租户账户ID
  encrypt_data.created_time
    integer    加密数据创建时间
  encrypt_data.updated_time
    integer    加密数据更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "encrypt_data": {
    "config": [
      {
        "is_encrypted": true,
        "name": "a",
        "value": "00000001000000015005F6399D69B268551A78D994EB7755B1FE47AE5EE02C0A1C2BA9E456F856ED"
      }
    ],
    "created_time": 1663917971,
    "description": "example",
    "domain_id": "fake_id",
    "id": "f8d1bdcc-2090-976c-1931-c90a39c0f12f",
    "ief_instance_id": "",
    "name": "test-demo",
    "project_id": "fake_id",
    "updated_time": 1663918375
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
