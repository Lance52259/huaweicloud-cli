# BatchResetServersPassword

批量重置弹性云服务器管理帐号（root用户或Administrator用户）的密码。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/cloudservers/os-reset-passwords`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --new_password
    required    string    body    新密码。
    
    当dry_run字段为true时，该字段为非必填字段，否则为必填字段。
    
    新密码的校验规则：
    
    - 允许输入的字符包括：!@%-_=+[]:./?
    - 禁止输入的字符包括：汉字及【】：；“”‘’、，。《》？￥…（）—— ·！~`#&^,{}*();"'<>|\ $
    - 复杂度上必须包含大写字母（A-Z）、小写字母（a-z）、数字（0-9）、以及允许的特殊字符中的3种以上搭配
    - 不能包含用户名 "Administrator" 和“root”及逆序字符
    - 不能包含用户名 "Administrator" 中连续3个字符
  --servers.[N].id
    required    string    body    云服务器ID。
  --dry_run
    optional    boolean    body    是否只预检此次请求。
    
    - true：发送检查请求，不会重置密码。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应结果。
    - false：发送正常请求，通过检查后并且进行重置密码请求。
    
    默认值：false
```

## 请求示例

```bash
hcloud ECS BatchResetServersPassword --cli-profile=profileName --project_id=value --new_password=value --servers.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  response.[N].id
    string    云服务器ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "response": [
    {
      "id": "616fb98f-46ca-475e-917e-2563e5a8cd19"
    },
    {
      "id": "516fb98f-46ca-475e-917e-2563e5a8cd12"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
