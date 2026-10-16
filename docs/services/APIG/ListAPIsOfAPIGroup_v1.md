# ListAPIsOfAPIGroup

查询租户名下的API分组概况：上架的API分组个数，未上架的API分组个数。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/resources/outline/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud APIG ListAPIsOfAPIGroup/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offsell_nums
    integer    未上架的API分组个数
  onsell_nums
    integer    已上架的API分组个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "offsell_nums": 2,
  "onsell_nums": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
