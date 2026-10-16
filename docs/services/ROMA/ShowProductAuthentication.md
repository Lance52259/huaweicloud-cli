# ShowProductAuthentication

查询产品鉴权信息

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/products/{{product_id}}/authentication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --product_id
    required    integer    path    产品ID
```

## 请求示例

```bash
hcloud ROMA ShowProductAuthentication --cli-profile=profileName --project_id=value --instance_id=value --product_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_name
    string    一型一密/一机一密的用户名
  password
    string    一型一密/一机一密的密码，输入要求：至少1个数字，1个大写字母，1个小写字母，1个特殊字符(~!@#$%^&*()-_=+|[{}];:<>/?)，长度8-32个字符
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "password": "*************",
  "user_name": "4MjxbCl4q461"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
