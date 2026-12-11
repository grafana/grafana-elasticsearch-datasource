import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import React, { useState } from 'react';

import { getDefaultTimeRange } from '@grafana/data';
import { FetchError } from '@grafana/runtime';

import { ElasticsearchDataQuery } from '../dataquery.gen';
import { mockComboboxRect } from '../test/helpers/mockCombobox';
import { ElasticDatasourceLike } from '../types';

import { IndexSelector } from './IndexSelector';
import { ElasticsearchProvider } from './QueryEditor/ElasticsearchQueryContext';

const query: ElasticsearchDataQuery = {
  refId: 'A',
  query: '',
  metrics: [{ id: '1', type: 'count' }],
  bucketAggs: [{ id: '2', type: 'date_histogram' }],
};

const getIndices = jest.fn<Promise<string[]>, []>();
const datasource = { getIndices } as unknown as ElasticDatasourceLike;

function renderIndexSelector(onChange: (value: string | undefined) => void = () => {}) {
  return render(
    <ElasticsearchProvider
      query={query}
      datasource={datasource}
      onChange={() => {}}
      onRunQuery={() => {}}
      range={getDefaultTimeRange()}
    >
      <IndexSelector onChange={onChange} />
    </ElasticsearchProvider>
  );
}

describe('IndexSelector', () => {
  beforeAll(() => {
    mockComboboxRect();
  });

  beforeEach(() => {
    getIndices.mockReset();
  });

  it('loads indices on mount and displays them when opened', async () => {
    getIndices.mockResolvedValue(['httplogs', 'infra']);
    renderIndexSelector();

    await waitFor(() => expect(getIndices).toHaveBeenCalledTimes(1));
    await userEvent.click(screen.getByRole('combobox'));

    expect(await screen.findByRole('option', { name: 'httplogs' })).toBeInTheDocument();
    expect(screen.getByRole('option', { name: 'infra' })).toBeInTheDocument();
    expect(getIndices).toHaveBeenCalledTimes(1);
  });

  it('does not repeat a selection while the parent query update is pending', async () => {
    getIndices.mockResolvedValue(['httplogs', 'infra']);
    const onChange = jest.fn();
    renderIndexSelector(onChange);

    await userEvent.click(screen.getByRole('combobox'));
    await userEvent.click(await screen.findByRole('option', { name: 'infra' }));
    await userEvent.click(screen.getByRole('combobox'));
    await userEvent.click(await screen.findByRole('option', { name: 'infra' }));

    expect(onChange).toHaveBeenCalledTimes(1);
    expect(onChange).toHaveBeenLastCalledWith('infra');
  });

  it('selects a controlled value without repeatedly emitting changes on rerender', async () => {
    getIndices.mockResolvedValue(['httplogs', 'infra']);
    const onChange = jest.fn();
    function ControlledIndexSelector() {
      const [value, setValue] = useState<string>();
      const [renders, setRenders] = useState(0);
      return (
        <ElasticsearchProvider
          query={{ ...query, index: value }}
          datasource={datasource}
          onChange={() => {}}
          onRunQuery={() => {}}
          range={getDefaultTimeRange()}
        >
          <IndexSelector
            value={value}
            onChange={(index) => {
              onChange(index);
              setValue(index);
              setRenders((count) => count + 1);
            }}
          />
          <button onClick={() => setRenders((count) => count + 1)}>Rerender {renders}</button>
        </ElasticsearchProvider>
      );
    }
    render(<ControlledIndexSelector />);
    await userEvent.click(screen.getByRole('combobox'));
    await userEvent.click(await screen.findByRole('option', { name: 'infra' }));
    await waitFor(() => expect(screen.getByRole('combobox')).toHaveValue('infra'));
    expect(onChange).toHaveBeenCalledTimes(1);
    expect(onChange).toHaveBeenLastCalledWith('infra');

    await userEvent.click(screen.getByRole('button', { name: /Rerender/ }));
    expect(onChange).toHaveBeenCalledTimes(1);
    expect(getIndices).toHaveBeenCalledTimes(1);

    await userEvent.click(screen.getByRole('combobox'));
    await userEvent.click(await screen.findByText('(Use datasource default index)'));
    await waitFor(() => expect(screen.getByRole('combobox')).toHaveValue('(Use datasource default index)'));
    expect(onChange).toHaveBeenCalledTimes(2);
    expect(onChange).toHaveBeenLastCalledWith(undefined);

    await userEvent.type(screen.getByRole('combobox'), 'custom-*');
    await userEvent.click(await screen.findByRole('option', { name: /custom-\*/ }));
    await waitFor(() => expect(screen.getByRole('combobox')).toHaveValue('custom-*'));
    expect(onChange).toHaveBeenCalledTimes(3);
    expect(onChange).toHaveBeenLastCalledWith('custom-*');
    expect(getIndices).toHaveBeenCalledTimes(1);
  });

  it('shows the FetchError message for a role without view_index_metadata', async () => {
    const error: FetchError = {
      status: 403,
      statusText: 'Forbidden',
      data: { message: 'Missing view_index_metadata privilege' },
      config: { url: '_resolve/index/*' },
    };
    getIndices.mockRejectedValue(error);
    renderIndexSelector();

    expect(
      await screen.findByText('Failed to load indices: Missing view_index_metadata privilege')
    ).toBeInTheDocument();
    await userEvent.click(screen.getByRole('combobox'));
    expect(await screen.findByText('(Use datasource default index)')).toBeInTheDocument();
  });

  it.each([
    ['FetchError without a message', { status: 403, statusText: 'Forbidden', data: null }, 'Forbidden'],
    ['FetchError without details', { status: 500, data: null }, 'Unknown error'],
    ['Error', new Error('Connection failed'), 'Connection failed'],
    ['unknown error', null, 'Unknown error'],
  ])('handles %s', async (_description, error, message) => {
    getIndices.mockRejectedValue(error);
    renderIndexSelector();

    expect(await screen.findByText(`Failed to load indices: ${message}`)).toBeInTheDocument();
  });
});
