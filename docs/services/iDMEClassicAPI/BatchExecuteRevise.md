# BatchExecuteRevise

本接口用于批量修订一个或多个指定的M-V模型数据实例。修订操作会基于当前实例创建一个新的修订版本，并自动将新实例的version字段更新为下一个修订版本号（例如从A升级到B）。修订后的新实例默认处于“已检入”状态。
在调用本接口前，请确保目标数据模型满足以下条件：
1. 已在应用设计态完成M-V模型实体（即“父模型”为“VersionObject”的数据实体）的创建与发布。具体操作请参见[创建数据实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0007.html)、[创建关系实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0022.html)和[应用发布](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0085.html)。
2. 已将对应应用成功部署至运行态。具体操作请参见[部署应用](https://support.huaweicloud.com/consog-idme/idme_consog_0022.html)。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`POST /rdm_{{identifier}}_app/publicservices/api/{{modelName}}/batchRevise`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --identifier
    required    string    path    **参数解释：**
    
    应用的唯一标识。
    
    - 于2023年06月01日之前创建的应用，其唯一标识为该应用的名称。
    - 于2023年06月01日之后创建的应用，其唯一标识为该应用的ID。
    获取方法请参见[获取运行服务清单 - ListEnvs](https://support.huaweicloud.com/api-idme/ListApps.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - 于2023年06月01日之前创建的应用：由英文字母和数字组成，长度为1-36个字符。
    - 于2023年06月01日之后创建的应用：由英文字母和数字组成，且长度为32个字符。
    
    **默认取值：**
    
    不涉及。
  --modelName
    required    string    path    **参数解释：**
    
    M-V模型的英文名称。
    
    **约束限制：**
    
    必须为已发布的M-V模型，单实体、关系实体不支持。
    
    **取值范围：**
    
    以大写字母开头，只能包含字母、数字、“_”，且长度为1-60个字符。
    
    **默认取值：**
    
    不涉及。
  --params.[N].masterId
    required    string    body    **参数解释：**
    
    主对象ID，用于定位需要修订的M-V模型实例所属的主对象。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
    
    **默认取值：**
    
    不涉及。
  --applicationId
    optional    string    body    **参数解释：**
    
    应用ID，用于指定实例所属的应用。
    当URL路径中已能明确应用上下文时，此参数可不传。
    获取方法请参见[获取租户下的应用清单 - ListApps](https://support.huaweicloud.com/api-idme/ListApps.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    由英文字母和数字组成，且长度固定为32个字符。
    
    **默认取值：**
    
    不涉及。
  --params.[N].creator
    optional    string    body    **参数解释：**
    
    创建者账号，记录本次生成的新版本的创建者信息。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].customLinkSet.[N]
    optional    array<string>    body    **参数解释：**
    
    关系实体名称集合，与workCopyType的值CUSTOM配合使用。
    指定需要继承的关系实体名称列表，仅继承这些关系实体对应的关系实例。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].modifier
    optional    string    body    **参数解释：**
    
    更新者账号，记录本次修订操作的操作人信息。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].workCopyType
    optional    string    body    **参数解释：**
    
    关系的复制类型，控制修订后的新版本是否继承原实例的关系实例。不同取值对应不同的关系继承策略，适用于不同的业务场景。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - BOTH：若存在关系实例引用此数据实例作为源端实例或目标端实例，修订后的数据实例将继承这些关系实例。
    - SOURCE：若存在关系实例引用此数据实例作为源端实例，修订后的数据实例将继承这些关系实例。
    - TARGET：若存在关系实例引用此数据实例作为目标端实例，修订后的数据实例将继承这些关系实例。
    - NONE：修订后的数据实例将不继承任何关系实例。
    - CUSTOM：若指定的关系实体集合对应的关系实例引用此数据实例作为源端实例或目标端实例，修订后的数据实例将继承这些关系实例。
    
    **默认取值：**
    
    不涉及。
  --params.[N].workingCopy
    optional    boolean    body    **参数解释：**
    
    修订后是否自动检出。若设置为true，修订后的新版本将自动处于已检出状态（生成工作副本），可直接进行编辑；若设置为false（默认），修订后的新版本处于已检入状态。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - true：修订后自动检出。
    - false：修订后不自动检出。
    
    **默认取值：**
    
    false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud iDMEClassicAPI BatchExecuteRevise --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI BatchExecuteRevise --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": [
      {
        "creator": "test1",
        "customLinkSet": [
          {}
        ],
        "masterId": 601815482655318016,
        "modifier": "test1",
        "workCopyType": "BOTH",
        "workingCopy": false
      }
    ]
  },
  "path": {
    "identifier": "value",
    "modelName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud iDMEClassicAPI BatchExecuteRevise --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    **参数解释：**
    
    请求结果。
    
    **取值范围：**
    
    - SUCCESS：请求成功。
    - FAIL：请求失败。
  data.[N].branch.className
    string    **参数解释：**
    
    类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.createTime
    string    **参数解释：**
    
    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.creator
    string    **参数解释：**
    
    创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.id
    string    **参数解释：**
    
    唯一标识。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].branch.lastUpdateTime
    string    **参数解释：**
    
    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.modifier
    string    **参数解释：**
    
    更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].branch.rdmExtensionType
    string    **参数解释：**
    
    扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.rdmVersion
    integer    **参数解释：**
    
    系统版本。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].branch.tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].branch.tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].branch.tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].branch.version
    string    **参数解释：**
    
    版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].checkOutTime
    string    **参数解释：**
    
    检出时间，使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。若实例未检出，返回null。
    
    **取值范围：**
    
    不涉及。
  data.[N].checkOutUserName
    string    **参数解释：**
    
    检出人名称。若实例未检出，返回null。
    
    **取值范围：**
    
    不涉及。
  data.[N].className
    string    **参数解释：**
    
    版本实例的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].createTime
    string    **参数解释：**
    
    版本实例的创建时间，使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].creator
    string    **参数解释：**
    
    版本实例的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].description
    string    **参数解释：**
    
    版本实例的描述信息，如工艺变更说明、设备规格备注等。
    
    **取值范围：**
    
    不涉及。
  data.[N].id
    string    **参数解释：**
    
    版本实例的唯一标识。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].iteration
    integer    **参数解释：**
    
    版本实例的迭代版本号，用于标识同一版本下的迭代次数。
    
    **取值范围：**
    
    不涉及。
  data.[N].kiaguid
    string    **参数解释：**
    
    KIA密级，用于数据资产的安全标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].lastUpdateTime
    string    **参数解释：**
    
    版本实例的最后更新时间，使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].latest
    boolean    **参数解释：**
    
    是否为最新版本。
    
    **取值范围：**
    
    - true：是最新版本。
    - false：不是最新版本。
  data.[N].latestIteration
    boolean    **参数解释：**
    
    是否为最新迭代版本。同一版本号下可能存在多次迭代，此字段标识是否为最后一次迭代。
    
    **取值范围：**
    
    - true：是最新迭代版本。
    - false：不是最新迭代版本。
  data.[N].latestVersion
    boolean    **参数解释：**
    
    是否为最新修订版本。
    
    **取值范围：**
    
    - true：是最新修订版本。
    - false：不是最新修订版本。
  data.[N].master.className
    string    **参数解释：**
    
    主对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.createTime
    string    **参数解释：**
    
    主对象的创建时间，使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.creator
    string    **参数解释：**
    
    主对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.id
    string    **参数解释：**
    
    主对象的唯一标识。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].master.lastUpdateTime
    string    **参数解释：**
    
    主对象的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.modifier
    string    **参数解释：**
    
    主对象的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].master.rdmExtensionType
    string    **参数解释：**
    
    主对象的扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.rdmVersion
    integer    **参数解释：**
    
    主对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].master.tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].master.tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].master.tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].modifier
    string    **参数解释：**
    
    版本实例的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].name
    string    **参数解释：**
    
    版本实例的中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].preVersionId
    string    **参数解释：**
    
    前序版本实例ID，用于追溯版本变更历史。
    
    **取值范围：**
    
    不涉及。
  data.[N].rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识，用于M-V模型实例的逻辑删除管理。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].rdmExtensionType
    string    **参数解释：**
    
    扩展类型，用于区分不同业务域的M-V模型实例。
    
    **取值范围：**
    
    不涉及。
  data.[N].rdmVersion
    integer    **参数解释：**
    
    系统版本号，用于数据版本控制与并发冲突检测。每次更新后自动递增。
    
    **取值范围：**
    
    不涉及。
  data.[N].securityLevel
    string    **参数解释：**
    
    安全密级，标识当前版本实例的访问控制级别。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].version
    string    **参数解释：**
    
    版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].versionCode
    integer    **参数解释：**
    
    业务版本内码，用于系统内部的版本排序与比较。
    
    **取值范围：**
    
    不涉及。
  data.[N].workingCopy
    boolean    **参数解释：**
    
    是否已检出。本接口要求实例必须处于未检出状态（workingCopy=false）方可更新。
    
    **取值范围：**
    
    - true：已检出（当前被某用户锁定编辑中）。
    - false：未检出（处于检入状态，可被管理员更新）。
  data.[N].workingState.alias
    string    **参数解释：**
    
    工作状态别名，用于系统内部的状态标。
    
    **取值范围：**
    
    不涉及。
  data.[N].workingState.cnName
    string    **参数解释：**
    
    工作状态中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].workingState.code
    string    **参数解释：**
    
    工作状态编码。
    
    **取值范围：**
    
    不涉及。
  data.[N].workingState.enName
    string    **参数解释：**
    
    工作状态英文名称。
    
    **取值范围：**
    
    不涉及。
  errors.[N]
    array<string>    **参数解释：**
    
    异常信息，当请求失败时返回具体的错误描述。
    
    **取值范围：**
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"result\": \"SUCCESS\",\n  \"data\": [\n    {\n      \"id\": \"601818968927248384\",\n      \"creator\": \"test1\",\n      \"modifier\": \"test1\",\n      \"createTime\": 2024-02-19T06:38:10.406+0000,\n      \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n      \"rdmVersion\": 4,\n      \"rdmDeleteFlag\": 0,\n      \"rdmExtensionType\": \"VersionModel\",\n      \"tenant\": {\n        \"id\": \"-1\",\n        \"creator\": \"xdmAdmin\",\n        \"modifier\": \"xdmAdmin\",\n        \"createTime\": 2023-12-01T01:25:21.000+0000,\n        \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"Tenant\",\n        \"tenant\": null,\n        \"className\": \"Tenant\",\n        \"name\": \"basicTenant\",\n        \"description\": \"默认租户\",\n        \"kiaguid\": null,\n        \"securityLevel\": \"internal\",\n        \"nameEn\": null,\n        \"code\": \"basicTenant\",\n        \"disableFlag\": false,\n        \"dataSource\": \"DefaultDataSource\"\n      },\n      \"className\": \"VersionModel\",\n      \"name\": \"modifier name\",\n      \"description\": \"modifier description\",\n      \"kiaguid\": \"18409de0386546f8af4bb6c1dc5cf50f\",\n      \"securityLevel\": \"internal\",\n      \"master\": {\n        \"id\": \"601815482655318016\",\n        \"creator\": \"test1\",\n        \"modifier\": \"test1\",\n        \"createTime\": 2024-02-19T06:38:10.419+0000,\n        \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n        \"rdmVersion\": 4,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"VersionModelMaster\",\n        \"tenant\": {\n          \"id\": \"-1\",\n          \"creator\": \"xdmAdmin\",\n          \"modifier\": \"xdmAdmin\",\n          \"createTime\": 2023-12-01T01:25:21.000+0000,\n          \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n          \"rdmVersion\": 1,\n          \"rdmDeleteFlag\": 0,\n          \"rdmExtensionType\": \"Tenant\",\n          \"tenant\": null,\n          \"className\": \"Tenant\",\n          \"name\": \"basicTenant\",\n          \"description\": \"默认租户\",\n          \"kiaguid\": null,\n          \"securityLevel\": \"internal\",\n          \"nameEn\": null,\n          \"code\": \"basicTenant\",\n          \"disableFlag\": false,\n          \"dataSource\": \"DefaultDataSource\"\n        },\n        \"className\": \"VersionModelMaster\"\n      },\n      \"branch\": {\n        \"id\": \"601818968927248385\",\n        \"creator\": \"test1\",\n        \"modifier\": \"test1\",\n        \"createTime\": 2024-02-19T06:38:10.464+0000,\n        \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n        \"rdmVersion\": 4,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"VersionModelBranch\",\n        \"tenant\": {\n          \"id\": \"-1\",\n          \"creator\": \"xdmAdmin\",\n          \"modifier\": \"xdmAdmin\",\n          \"createTime\": 2023-12-01T01:25:21.000+0000,\n          \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n          \"rdmVersion\": 1,\n          \"rdmDeleteFlag\": 0,\n          \"rdmExtensionType\": \"Tenant\",\n          \"tenant\": null,\n          \"className\": \"Tenant\",\n          \"name\": \"basicTenant\",\n          \"description\": \"默认租户\",\n          \"kiaguid\": null,\n          \"securityLevel\": \"internal\",\n          \"nameEn\": null,\n          \"code\": \"basicTenant\",\n          \"disableFlag\": false,\n          \"dataSource\": \"DefaultDataSource\"\n        },\n        \"className\": \"VersionModelBranch\",\n        \"version\": \"A\"\n      },\n      \"latest\": true,\n      \"latestIteration\": true,\n      \"versionCode\": 1,\n      \"iteration\": 1,\n      \"version\": \"A\",\n      \"latestVersion\": true,\n      \"workingCopy\": false,\n      \"workingState\": {\n        \"code\": \"CHECKED_IN\",\n        \"cnName\": \"已检入\",\n        \"enName\": \"checked in\",\n        \"alias\": \"CHECKED_IN\"\n      },\n      \"checkOutUserName\": null,\n      \"checkOutTime\": null,\n      \"preVersionId\": null\n    }\n  ],\n  \"errors\": []\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
