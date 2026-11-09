# UpdateUserRepositoryAuth

更新镜像权限

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PATCH /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/access`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --[N].auth
    optional    integer    body    用户权限，7表示管理权限，3表示编辑权限，1表示读取权限
  --[N].user_id
    optional    string    body    用户id，需要从IAM服务获取
  --[N].user_name
    optional    string    body    用户名，需要从IAM服务获取
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR UpdateUserRepositoryAuth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateUserRepositoryAuth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth": 1,
    "user_id": "fb3f175c1fd146ab8cdae3272be6107b",
    "user_name": "user01"
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR UpdateUserRepositoryAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
