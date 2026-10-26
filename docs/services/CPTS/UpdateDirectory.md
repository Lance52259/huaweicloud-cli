# UpdateDirectory

修改目录

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/test-suites/{{test_suite_id}}/directory/{{directory_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --directory_id
    required    integer    path    目录id
  --test_suite_id
    required    integer    path    测试工程id
  --name
    required    string    body    目录名称
```

## 请求示例

```bash
hcloud CPTS UpdateDirectory --cli-profile=profileName --project_id=value --directory_id=1 --test_suite_id=1 --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
