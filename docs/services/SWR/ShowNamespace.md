# ShowNamespace

获取组织详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
```

## 请求示例

```bash
hcloud SWR ShowNamespace --cli-profile=profileName --namespace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    id
  name
    string    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  creator_name
    string    IAM用户名
  auth
    integer    用户权限。7表示管理权限，3表示编辑权限，1表示读取权限。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth": 7,
  "creator_name": "liugenping",
  "id": 1422,
  "name": "huawei"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
