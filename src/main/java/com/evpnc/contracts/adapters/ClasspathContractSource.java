package com.evpnc.contracts.adapters;

import com.evpnc.contracts.application.ports.ContractSource;
import java.io.FileNotFoundException;
import java.io.IOException;

public final class ClasspathContractSource implements ContractSource {
    @Override
    public byte[] read(String path) throws IOException {
        try (var in = ClasspathContractSource.class.getClassLoader().getResourceAsStream(path)) {
            if (in == null) {
                throw new FileNotFoundException(path);
            }
            return in.readAllBytes();
        }
    }
}
