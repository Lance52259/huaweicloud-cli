# ShowSecCompileSummary

根据任务ID获取安全编译选项统计数据

- 云服务：DevSecurity（DevSecurity）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sbc/task/summary/seccompile`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    query    任务ID，创建任务时返回的ID
```

## 请求示例

```bash
hcloud DevSecurity ShowSecCompileSummary --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    object    响应信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "all_file_nums": 0,
    "items": [
      {
        "desc": "立即绑定",
        "index": "9.1",
        "name": "BIND_NOW",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "high"
      },
      {
        "desc": "堆栈不可执行",
        "index": "9.2",
        "name": "NX",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "high"
      },
      {
        "desc": "地址无关",
        "index": "9.3",
        "name": "PIC",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "high"
      },
      {
        "desc": "随机化",
        "index": "9.4",
        "name": "PIE",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "high"
      },
      {
        "desc": "GOT表保护",
        "index": "9.5",
        "name": "RELRO",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "high"
      },
      {
        "desc": "栈保护",
        "index": "9.6",
        "name": "SP",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "high"
      },
      {
        "desc": "动态库搜索路径（禁选）",
        "index": "9.7",
        "name": "NO Rpath/Runpath",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "high"
      },
      {
        "desc": "Fortify Source",
        "index": "9.8",
        "name": "FS",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "medium"
      },
      {
        "desc": "整数溢出检查",
        "index": "9.9",
        "name": "Ftrapv",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "medium"
      },
      {
        "desc": "删除符号表",
        "index": "9.10",
        "name": "Strip",
        "result": {
          "count": 0,
          "coverage": "N/A"
        },
        "severity": "high"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
