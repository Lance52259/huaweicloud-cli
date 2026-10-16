# ESW (ESW) Error Codes

This file is the model error code table for all operations of the service ESW. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| l2cg.9920 | 409 | The enterprise switch is not running. | Check whether the instance status specified in the request is active. Try again after the instance status changes to active. |
| l2cg.9923 | 404 | The enterprise switch does not exist. | Check whether the instance ID specified in the request is correct. |
| l2cg.9907 | 409 | The enterprise switch cannot be deleted because it contains Layer 2 connections. | Delete all Layer 2 connections and try again. |
| l2cg.9941 | 400 | The enterprise switch flavor does not exist. | Check whether the flavor specified in the request is correct. |
| l2cg.9901 | 400 | The tunnel IP address of the enterprise switch is unavailable. | Use an unused IP address and try again. |
| l2cg.9921 | 409 | The enterprise switch cannot be deleted in the current state. | If the instance status is build, wait until the instance is created and try again. |
| l2cg.9922 | 409 | The tunnel subnet of the enterprise switch cannot be the same as the Layer 2 connection subnet of any instance. | Replace the tunnel subnet specified in the request body and ensure that the tunnel subnet is not used by any Layer 2 connection. |
| l2cg.9930 | 409 | A Layer 2 connection in the current status cannot be deleted. | Wait until the Layer 2 connection is created and try again. |
| l2cg.9904 | 404 | The Layer 2 connection does not exist. | Check whether the Layer 2 connection ID in the request is correct. |
| l2cg.9931 | 403 | This operation is not allowed because its enterprise switch is frozen. | Wait until the instance status is restored to active and try again. |
| l2cg.9932 | 409 | The maximum number of Layer 2 connections on this enterprise switch has been reached. | Use an instance with higher specifications. |
| l2cg.9933 | 409 | This Layer 2 connection subnet cannot be the same as the tunnel subnet of any instance. | Replace the Layer 2 connection subnet specified in the request body and ensure that the subnet is not used as the tunnel subnet of any instance. |
| l2cg.9935 | 409 | The remote tunnel VNI and tunnel IP address of a Layer 2 connection must be different from any other connection of the same enterprise switch. | Ensure that the remote tunnel VNI and tunnel IP address are different from those of other Layer 2 connections. |
| l2cg.9936 | 409 | Each subnet can only be associated with one Layer 2 connection. | Ensure that the subnet specified in the request is not used by other Layer 2 connections. |
| l2cg.9950 | 404 | The virtual IP address port does not exist. | Check whether the virtual IP address specified in the request exists. |

