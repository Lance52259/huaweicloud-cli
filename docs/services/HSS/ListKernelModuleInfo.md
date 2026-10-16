# ListKernelModuleInfo

查询指定主机的内核模块信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/{{host_id}}/kernel-module`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --name
    optional    string    query    **参数解释**:
    内核模块名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ListKernelModuleInfo --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].name
    string    **参数解释**:
    内核模块名称
    **取值范围**:
    字符长度0-256
  data_list.[N].file_name
    string    **参数解释**:
    文件名称
    **取值范围**:
    字符长度0-256
  data_list.[N].version
    string    **参数解释**:
    内核模块版本号
    **取值范围**:
    字符长度0-64
  data_list.[N].srcversion
    string    **参数解释**:
    源码版本号
    **取值范围**:
    字符长度0-64
  data_list.[N].path
    string    **参数解释**:
    文件路径
    **取值范围**:
    字符长度0-1024
  data_list.[N].size
    integer    **参数解释**:
    文件大小
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].mode
    string    **参数解释**:
    文件权限
    **取值范围**:
    字符长度0-32
  data_list.[N].uid
    integer    **参数解释**:
    文件用户ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].ctime
    integer    **参数解释**:
    文件创建时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].mtime
    integer    **参数解释**:
    最后修改时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].hash
    string    **参数解释**:
    文件哈希
    **取值范围**:
    字符长度0-64
  data_list.[N].desc
    string    **参数解释**:
    内核模块描述信息
    **取值范围**:
    字符长度0-256
  data_list.[N].record_time
    integer    **参数解释**:
    扫描时间
    **取值范围**:
    最小值0，最大值2^63-1
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "ctime": 1722251563,
      "desc": "low-level driver for generic ATA",
      "file_name": "ata_generic.ko.xz",
      "hash": "f7192af88bf211e1c5b981a10e6c0a6b612163da6f336fd1d7cee95109a42e7c",
      "mode": "-rw-r--r--",
      "mtime": 1720817879,
      "name": "ata_generic",
      "path": "/lib/modules/5.14.0-480.el9.x86_64/kernel/drivers/ata/ata_generic.ko.xz",
      "record_time": 1758187585087,
      "size": 7432,
      "srcversion": "31299D553C1274E39FAADC4",
      "uid": 0,
      "version": "0.2.15"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
