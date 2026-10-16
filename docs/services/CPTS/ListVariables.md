# ListVariables

查询全局变量

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/variables/{{variable_type}}/test-suites/{{test_suite_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --test_suite_id
    required    integer    path    测试工程id
  --variable_type
    required    integer    path    变量类型
```

## 请求示例

```bash
hcloud CPTS ListVariables --cli-profile=profileName --project_id=value --test_suite_id=1 --variable_type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应吗
  message
    string    响应消息
  variable_list.[N].file_size
    integer    文件大小
  variable_list.[N].id
    integer    变量id
  variable_list.[N].is_quoted
    boolean    是否被引用
  variable_list.[N].name
    string    变量名称
  variable_list.[N].variable.[N]
    array<object>    变量值
  variable_list.[N].variable_type
    integer    变量类型（1：整数；2：枚举；3：文件[；5：文本](tag:hws,hws_hk)）
  variable_list.[N].variable_mode
    integer    变量读取模式，0：顺序模式；1：随机模式
  variable_list.[N].share_mode
    integer    变量共享模式，0：用例模式；1：并发模式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "variable_list": [
    {
      "file_size": 0,
      "id": 37615,
      "is_quoted": false,
      "name": "var1",
      "share_mode": 0,
      "variable": [
        1,
        20
      ],
      "variable_mode": 0,
      "variable_type": 1
    },
    {
      "file_size": 0,
      "id": 36306,
      "is_quoted": true,
      "name": "var2",
      "share_mode": 0,
      "variable": [
        "domain-example.com"
      ],
      "variable_mode": 0,
      "variable_type": 2
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
