# AddVaultResource

向存储库添加资源

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vaults/{{vault_id}}/addresources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault_id
    required    string    path    存储库ID
  --resources.[N].id
    required    string    body    **参数解释：**
    待备份资源ID，获取方法请参见[查询存储库绑定资源信息](ShowVault.xml)，[查询资源可保护性](ShowProtectable.xml)
    **约束限制：**
    需要该资源暂未绑定到存储库中，且属于可备份的状态
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --resources.[N].type
    required    string    body    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  --resources.[N].extra_info.exclude_volumes.[N]
    optional    array<string>    body    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  --resources.[N].extra_info.include_volumes.[N].id
    optional    string    body    卷ID，仅支持uuid
  --resources.[N].extra_info.include_volumes.[N].os_version
    optional    string    body    操作系统类型
  --resources.[N].name
    optional    string    body    名称
```

## 请求示例

1. 执行 `hcloud CBR AddVaultResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR AddVaultResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resources": [
      {
        "extra_info": {
          "exclude_volumes": [
            {}
          ],
          "include_volumes": [
            {
              "id": "value",
              "os_version": "value"
            }
          ]
        },
        "id": "value",
        "name": "value",
        "type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud CBR AddVaultResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  add_resource_ids.[N]
    array<string>    已添加的资源ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "add_resource_ids": [
    "97595625-198e-4e4d-879b-9d53f68ba551"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
