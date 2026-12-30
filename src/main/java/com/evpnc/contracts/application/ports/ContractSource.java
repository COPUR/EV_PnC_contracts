package com.evpnc.contracts.application.ports;

import java.io.IOException;

public interface ContractSource {
    byte[] read(String path) throws IOException;
}
